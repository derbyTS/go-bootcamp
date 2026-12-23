package main

import (
	"context"
	"log"
	"net"

	pb "simplegrpcserver/proto/gen"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedCalculateServiceServer
}

func (s *server) Add(ctx context.Context, req *pb.AddRequest) (*pb.AddResponse, error) {
	// These commented lines are not included, just trying to experiment
	// req = &pb.AddRequest{A: 42, B: 10}
	// a := req.GetA()

	sum := req.A + req.B
	log.Println("trying to pring something")
	log.Println("Sum: ", sum)

	return &pb.AddResponse{
		Sum: sum,
	}, nil
}

func main() {
	port := ":50051"
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatal("Failed to listen", lis)
		return
	}

	grpcServer := grpc.NewServer()

	pb.RegisterCalculateServiceServer(grpcServer, &server{})

	log.Println("Server is running on port", port)
	err = grpcServer.Serve(lis)
	if err != nil {
		log.Fatal("Failed to serve ", lis)
		return
	}
}
