# PokerEval – Deployment Guide

## Prerequisites

| Tool | Purpose |
|------|---------|
| **Docker Desktop** | Build & test containers locally |
| **Google Cloud SDK (`gcloud`)** | Manage GCP resources |
| **kubectl** | Control Kubernetes cluster |
| **Go 1.23+** | Test backend locally (optional) |
| **Flutter SDK** | Test frontend locally (optional) |
| **k6** | Run load tests |

## Step 0: GCP Setup

```bash
PROJECT_ID="your-project-id"   # change this!
REGION="us-central1"
ZONE="us-central1-a"

gcloud config set project $PROJECT_ID
gcloud services enable container.googleapis.com artifactregistry.googleapis.com
```

### Create & Bind Environment Tag

```bash
# Create tag key and values
gcloud resource-manager tags keys create environment --parent=projects/$PROJECT_ID

TAG_KEY_ID=$(gcloud resource-manager tags keys list --parent=projects/$PROJECT_ID --format="value(name)" | grep environment)

gcloud resource-manager tags values create dev --parent=$TAG_KEY_ID
gcloud resource-manager tags values create test --parent=$TAG_KEY_ID
gcloud resource-manager tags values create prod --parent=$TAG_KEY_ID

# Bind "dev" tag to project
TAG_VALUE_ID=$(gcloud resource-manager tags values list --parent=$TAG_KEY_ID --filter="shortName=dev" --format="value(name)")

gcloud resource-manager tags bindings create \
  --tag-value=$TAG_VALUE_ID \
  --parent=//cloudresourcemanager.googleapis.com/projects/$PROJECT_ID \
  --location=global
```

---

## Part 1 – Local Testing

### Backend

```bash
cd backend
go test ./... -v
go run .
```

```bash
# Health check
curl http://localhost:8080/healthz

# Evaluate
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d '{"hand":["HA","HK"],"community":["HQ","HJ","HT","S2","D5"]}'

# Compare
curl -X POST http://localhost:8080/compare \
  -H "Content-Type: application/json" \
  -d '{"hand1":["HA","HK"],"hand2":["SA","SK"],"community":["HQ","HJ","HT","S2","D5"]}'

# Simulate
curl -X POST http://localhost:8080/simulate \
  -H "Content-Type: application/json" \
  -d '{"hand":["HA","HK"],"community":[],"numPlayers":4,"numSimulations":1000}'
```

### Docker Compose (Full Stack)

```bash
docker compose up --build
```

Open `http://localhost` in your browser.

### Load Test (Local)

```bash
k6 run -e BASE_URL=http://localhost:8080 loadtest/k6-backend.js
```

Ramps up to 20 concurrent users over 50s. Checks: 95% of requests < 500ms, error rate < 1%.

```bash
docker compose down  # cleanup
```

---

## Part 2 – GKE Deployment

### 2.1 Artifact Registry

```bash
gcloud artifacts repositories create pokereval \
  --repository-format=docker \
  --location=$REGION \
  --description="PokerEval Docker images"

gcloud auth configure-docker "$REGION-docker.pkg.dev"
```

### 2.2 Grant GKE Nodes Access to Registry

```bash
PROJECT_NUMBER=$(gcloud projects describe $PROJECT_ID --format="value(projectNumber)")

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${PROJECT_NUMBER}-compute@developer.gserviceaccount.com" \
  --role="roles/artifactregistry.reader"
```

### 2.3 Create GKE Cluster

```bash
gcloud container clusters create pokereval \
  --zone=$ZONE \
  --machine-type=e2-medium \
  --num-nodes=2 \
  --disk-size=20

gcloud container clusters get-credentials pokereval --zone=$ZONE
```

### 2.4 Build & Push Images (amd64)

```bash
docker buildx build --platform linux/amd64 \
  -t "$REGION-docker.pkg.dev/$PROJECT_ID/pokereval/backend:1.0" \
  --push ./backend

docker buildx build --platform linux/amd64 \
  -t "$REGION-docker.pkg.dev/$PROJECT_ID/pokereval/frontend:1.0" \
  --push ./frontend
```

### 2.5 Deploy Backend

Update the image in `k8s/backend-deployment.yaml`:
```yaml
image: us-central1-docker.pkg.dev/<PROJECT_ID>/pokereval/backend:1.0
```

```bash
kubectl apply -f k8s/backend-deployment.yaml
kubectl apply -f k8s/backend-service.yaml

# Test via port-forward (ClusterIP — no external access)
kubectl port-forward service/pokereval-backend 8080:8080
curl http://localhost:8080/healthz
```

### 2.6 Deploy Frontend

Update the image in `k8s/frontend-deployment.yaml`:
```yaml
image: us-central1-docker.pkg.dev/<PROJECT_ID>/pokereval/frontend:1.0
```

```bash
kubectl apply -f k8s/frontend-deployment.yaml
kubectl apply -f k8s/frontend-service.yaml
kubectl get services pokereval-frontend --watch
```

Once `EXTERNAL-IP` is assigned, open `http://<FRONTEND_EXTERNAL_IP>` in your browser.

### 2.7 Logs & Debugging

```bash
kubectl logs -l app=pokereval-backend --tail=50
kubectl logs -l app=pokereval-frontend --tail=50
kubectl describe pod -l app=pokereval-backend
```

### 2.8 Rolling Update

```bash
docker buildx build --platform linux/amd64 \
  -t "$REGION-docker.pkg.dev/$PROJECT_ID/pokereval/backend:1.1" \
  --push ./backend

kubectl set image deployment/pokereval-backend \
  pokereval-backend="$REGION-docker.pkg.dev/$PROJECT_ID/pokereval/backend:1.1"

kubectl rollout status deployment/pokereval-backend

# Rollback if needed
kubectl rollout undo deployment/pokereval-backend
```

### 2.9 Load Test Against GKE

```bash
k6 run -e BASE_URL=http://<FRONTEND_EXTERNAL_IP> loadtest/k6-backend.js
```

---

## Part 3 – Cleanup

```bash
gcloud container clusters delete pokereval --zone=$ZONE

gcloud artifacts docker images delete "$REGION-docker.pkg.dev/$PROJECT_ID/pokereval/backend" --delete-tags
gcloud artifacts docker images delete "$REGION-docker.pkg.dev/$PROJECT_ID/pokereval/frontend" --delete-tags

gcloud artifacts repositories delete pokereval --location=$REGION

# Or delete the entire project
gcloud projects delete $PROJECT_ID
```