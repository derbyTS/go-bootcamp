package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"simplegrpcserver/proto/gen/farewell"

	// "time"

	pb "simplegrpcserver/proto/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	_ "google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

type server struct {
	pb.UnimplementedCalculateServiceServer
	pb.BidFarewellServer // It always recommend to use Unimplemented but to demo it works
	// farewellpb.UnimplementedAufwiedershenServiceServer
}

type serverGreeter struct {
	pb.UnimplementedGreetServiceServer
}

func (s *server) Add(ctx context.Context, req *pb.AddRequest) (*pb.AddResponse, error) {
	// These commented lines are not included, just trying to experiment
	// req = &pb.AddRequest{A: 42, B: 10}
	// a := req.GetA()

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		log.Println("No metadata received")
	}
	log.Println("Metadata: ", md)
	val1, ok := md["authorization"]
	if !ok {
		log.Println("No metadata received")
	}
	log.Println("Autorization: ", val1[0])

	// Set response headers
	responseHeaders := metadata.Pairs(
		"key1",
		"testheader",
		"key2",
		"test1",
	) // Remember the key normalization makes the key lowercase
	err := grpc.SendHeader(ctx, responseHeaders)
	if err != nil {
		log.Println("Error sending header")
		return nil, err
	}

	sum := req.A + req.B
	log.Println("trying to print something")
	log.Println("Sum: ", sum)

	// set trailer
	// Takenote: Trailers exist for information that is only known after the handler runs
	trailer := metadata.Pairs("testtrailer1", "testtrailer1", "testtrailer2", "testtrailer2")
	err = grpc.SetTrailer(ctx, trailer)
	if err != nil {
		log.Println("Error setting trailer")
		return nil, err
	}

	// time.Sleep(11 * time.Second)// I just test timeout here
	return &pb.AddResponse{
		Sum: sum,
	}, nil
}

func (s *serverGreeter) Add(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	return &pb.HelloResponse{
		Message: fmt.Sprintf("Hello %s. Nice to received request from you\n", req.Name),
	}, nil
}

func (s *serverGreeter) Greet(
	ctx context.Context,
	req *pb.HelloRequest,
) (*pb.HelloResponse, error) {
	return &pb.HelloResponse{
		Message: fmt.Sprintf("Hello %s. Nice to received request from you\n", req.Name),
	}, nil
}

func (s *server) BidGoodBye(
	ctx context.Context,
	req *farewellpb.GoodbyeRequest,
) (*farewellpb.GoodbyeResponse, error) {
	return &farewellpb.GoodbyeResponse{
		Message: fmt.Sprintf("Goodbye %s. Nice to received request from you\n", req.Name),
	}, nil
}

func main() {
	cert := "cert.pem"
	key := "key.pem"

	port := ":50051"
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalln("Failed to listen", lis)
		return
	}

	credentials, err := credentials.NewServerTLSFromFile(cert, key)
	if err != nil {
		log.Fatalln("Failed to load credentials", err)
		return
	}
	grpcServer := grpc.NewServer(grpc.Creds(credentials))

	pb.RegisterCalculateServiceServer(grpcServer, &server{})
	pb.RegisterGreetServiceServer(grpcServer, &serverGreeter{})
	pb.RegisterBidFarewellServer(grpcServer, &server{})
	// farewellpb.RegisterAufwiedershenServiceServer(grpcServer, &server{})

	reflection.Register(grpcServer)
	log.Println("Server is running on port", port)
	err = grpcServer.Serve(lis)
	if err != nil {
		log.Fatal("Failed to serve ", lis)
		return
	}
}
