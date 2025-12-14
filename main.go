package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	checker "github.com/impruthvi/pulse-check-apis/checker/v1"
	"github.com/impruthvi/pulse-check-checker/service"
)

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	checkerService := service.New(service.Dependencies{})

	checker.RegisterCheckerServiceServer(grpcServer, checkerService)

	log.Println("✅ Checker service running on :50052")

	// Start server
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
