package main

import (
	"context"
	"log"
	"net"
	"net/http"

	pb "github.com/awesomechap/TempConv/backend/gen/tempconv"
	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedTempConvServiceServer
}

func celsiusToFahrenheit(c float64) float64 {
	return c*9.0/5.0 + 32.0
}

func fahrenheitToCelsius(f float64) float64 {
	return (f - 32.0) * 5.0 / 9.0
}

func (s *server) CelsiusToFahrenheit(_ context.Context, req *pb.TempRequest) (*pb.TempResponse, error) {
	return &pb.TempResponse{
		Input:  req.Value,
		Output: celsiusToFahrenheit(req.Value),
	}, nil
}

func (s *server) FahrenheitToCelsius(_ context.Context, req *pb.TempRequest) (*pb.TempResponse, error) {
	return &pb.TempResponse{
		Input:  req.Value,
		Output: fahrenheitToCelsius(req.Value),
	}, nil
}

func main() {
	grpcServer := grpc.NewServer()
	pb.RegisterTempConvServiceServer(grpcServer, &server{})

	wrappedGrpc := grpcweb.WrapServer(grpcServer,
		grpcweb.WithOriginFunc(func(origin string) bool { return true }),
		grpcweb.WithAllowedRequestHeaders([]string{"*"}),
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/c2f", handleC2F)
	mux.HandleFunc("/f2c", handleF2C)
	mux.HandleFunc("/healthz", handleHealthz)

	handler := corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if wrappedGrpc.IsGrpcWebRequest(r) || wrappedGrpc.IsAcceptableGrpcCorsRequest(r) {
			wrappedGrpc.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	}))

	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Println("TempConv server listening on :8080")
	log.Fatal(http.Serve(lis, handler))
}
