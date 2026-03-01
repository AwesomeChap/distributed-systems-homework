# TempConv

Temperature converter using gRPC + Protocol Buffers, Go backend, and Flutter web frontend. Deployed on Google Kubernetes Engine (GKE).

## Prerequisites

- **Go** (1.25+)
- **Flutter** (3.38+)
- **Docker** (with buildx)
- **kubectl**
- **gcloud** CLI (google-cloud-sdk + gke-gcloud-auth-plugin)
- **k6** (for load tests)

---

## Step 0: GCP Setup

```bash
PROJECT_ID="your-project-id"   # change this!
REGION="your-region"
ZONE="your-zone"

gcloud config set project $PROJECT_ID
gcloud services enable container.googleapis.com artifactregistry.googleapis.com
```

### Create & Bind Environment Tag

```bash
gcloud resource-manager tags keys create environment --parent=projects/$PROJECT_ID

TAG_KEY_ID=$(gcloud resource-manager tags keys list --parent=projects/$PROJECT_ID --format="value(name)" | grep environment)

gcloud resource-manager tags values create dev --parent=$TAG_KEY_ID
gcloud resource-manager tags values create test --parent=$TAG_KEY_ID
gcloud resource-manager tags values create prod --parent=$TAG_KEY_ID

TAG_VALUE_ID=$(gcloud resource-manager tags values list --parent=$TAG_KEY_ID --filter="shortName=dev" --format="value(name)")

gcloud resource-manager tags bindings create \
  --tag-value=$TAG_VALUE_ID \
  --parent=//cloudresourcemanager.googleapis.com/projects/$PROJECT_ID \
  --location=global
```

---

## Step 1: Local Testing

### Backend

```bash
cd backend
go test ./...    # run unit tests
go run .         # start server on port 8080
```

```bash
curl "http://localhost:8080/c2f?c=0"      # {"input":0,"output":32}
curl "http://localhost:8080/f2c?f=212"    # {"input":212,"output":100}
curl "http://localhost:8080/healthz"      # {"status":"ok"}
```

### Frontend

```bash
cd frontend
flutter pub get
flutter run -d web-server --web-port 8081 --dart-define=API_BASE_URL=http://localhost:8080
```

Open `http://localhost:8081` in your browser.

### Load Test (Local)

```bash
k6 run -e BASE_URL=http://localhost:8080 loadtest/k6-backend.js
```

---

## Step 2: Build Docker Images (amd64)

GKE nodes are amd64, so always build with `--platform linux/amd64`.

```bash
# Backend
docker buildx build --platform linux/amd64 -t tempconv-backend:local ./backend
docker run --rm -p 8080:8080 tempconv-backend:local
curl "http://localhost:8080/c2f?c=0"

# Frontend
docker buildx build --platform linux/amd64 \
  --build-arg API_BASE_URL=http://localhost:8080 \
  -t tempconv-frontend:local ./frontend
docker run --rm -p 8081:80 tempconv-frontend:local
```

Open `http://localhost:8081` to verify.

---

## Step 3: Artifact Registry & GKE Cluster

```bash
# Create registry
gcloud artifacts repositories create tempconv \
  --repository-format=docker \
  --location=$REGION \
  --description="TempConv images"

gcloud auth configure-docker "$REGION-docker.pkg.dev"

# Grant GKE nodes pull access
PROJECT_NUMBER=$(gcloud projects describe $PROJECT_ID --format="value(projectNumber)")

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${PROJECT_NUMBER}-compute@developer.gserviceaccount.com" \
  --role="roles/artifactregistry.reader"

# Create GKE cluster
gcloud container clusters create tempconv \
  --zone $ZONE \
  --machine-type e2-medium \
  --num-nodes 2 \
  --disk-type pd-standard \
  --disk-size 20

gcloud container clusters get-credentials tempconv --zone $ZONE
```

---

## Step 4: Deploy Backend

```bash
# Build and push
docker buildx build --platform linux/amd64 \
  -t "$REGION-docker.pkg.dev/$PROJECT_ID/tempconv/backend:1.0" \
  --push ./backend
```

Update the image in `k8s/backend-deployment.yaml`:
```yaml
image: <REGION>-docker.pkg.dev/<PROJECT_ID>/tempconv/backend:1.0
```

```bash
kubectl apply -f k8s/backend-deployment.yaml
kubectl apply -f k8s/backend-service.yaml

# Wait for external IP (1-2 min)
kubectl get services tempconv-backend --watch
```

Once assigned, save the IP and test:
```bash
BACKEND_IP="<EXTERNAL_IP>"
curl "http://${BACKEND_IP}:8080/c2f?c=0"
curl "http://${BACKEND_IP}:8080/healthz"
```

---

## Step 5: Deploy Frontend

```bash
# Build with backend URL baked in
docker buildx build --platform linux/amd64 \
  --build-arg API_BASE_URL=http://${BACKEND_IP}:8080 \
  -t "$REGION-docker.pkg.dev/$PROJECT_ID/tempconv/frontend:1.0" \
  --push ./frontend
```

Update the image in `k8s/frontend-deployment.yaml`:
```yaml
image: <REGION>-docker.pkg.dev/<PROJECT_ID>/tempconv/frontend:1.0
```

```bash
kubectl apply -f k8s/frontend-deployment.yaml
kubectl apply -f k8s/frontend-service.yaml
kubectl get services tempconv-frontend --watch
```

Open `http://<FRONTEND_EXTERNAL_IP>` once the IP is assigned.

---

## Step 6: Load Test Against GKE

```bash
k6 run -e BASE_URL=http://${BACKEND_IP}:8080 loadtest/k6-backend.js
```

Ramps up to 20 concurrent users over 50s. Checks: 95% of requests < 200ms, error rate < 1%.

---

## Rolling Update

```bash
docker buildx build --platform linux/amd64 \
  -t "$REGION-docker.pkg.dev/$PROJECT_ID/tempconv/backend:1.1" \
  --push ./backend

kubectl set image deployment/tempconv-backend \
  backend="$REGION-docker.pkg.dev/$PROJECT_ID/tempconv/backend:1.1"

kubectl rollout status deployment/tempconv-backend

# Rollback if needed
kubectl rollout undo deployment/tempconv-backend
```

---

## Cleanup

```bash
gcloud container clusters delete tempconv --zone $ZONE
gcloud artifacts repositories delete tempconv --location=$REGION
```