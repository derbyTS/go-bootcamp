package main

import (
	"context"
	"crypto/tls"
	"embed"
	"log"
	"net"
	"net/http"
	"os"

	pb "grpcgatewayproject/proto/gen"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

//go:embed .env
var envFile embed.FS

func loadEnvFromEmbeddedFile() {
	content, err := envFile.ReadFile(".env")
	if err != nil {
		log.Fatalf("Error reading .env file: %v", err)
	}

	// Create a temp file to load env vars
	tempfile, err := os.CreateTemp("", ".env")
	if err != nil {
		log.Fatalf("Error creating temp file: %v", err)
	}
	defer os.Remove(tempfile.Name())

	// Write content of the embedded .env file to the file
	_, err = tempfile.Write(content)
	if err != nil {
		log.Fatalf("Error creating temp file: %v", err)
	}

	err = tempfile.Close()
	if err != nil {
		log.Fatalf("Error closing temp file: %v", err)
	}

	// Load env variables
	err = godotenv.Load(tempfile.Name())
	if err != nil {
		log.Fatalf("Error loading temp file: %v", err)
	}
}

// server is used to implement mainapi.GreeterServer.
type server struct {
	pb.UnimplementedGreeterServer
}

// Greet implements mainapi.GreeterServer
func (s *server) Greet(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	// Validate the incoming request
	err := req.Validate()
	if err != nil {
		log.Printf("Validation failed: %v", err)
		// Return an invalid argument error if validation fails
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request: %v", err)
	}

	return &pb.HelloResponse{Message: "Hello, " + req.GetName()}, nil
}

func runGRPCServer(cert, key string) {
	creds, err := credentials.NewServerTLSFromFile(cert, key)
	if err != nil {
		log.Fatal("Failed to load TSL cert: ", err)
	}

	// Create a listener on TCP port 50051
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create a gRPC server
	grpcServer := grpc.NewServer(grpc.Creds(creds))
	pb.RegisterGreeterServer(grpcServer, &server{})

	reflection.Register(grpcServer)

	log.Println("gRPC server is running on port :50051...")
	// Start the server
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func loadTLSCerentials(cert, key string) tls.Certificate {
	certificate, err := tls.LoadX509KeyPair(cert, key)
	if err != nil {
		log.Fatal("Failed to load certificates: ", err)
	}
	return certificate
}

func runGatewayServer(cert, key string) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mux := runtime.NewServeMux()
	// opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())} // without TLS
	opts := []grpc.DialOption{grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))}
	err := pb.RegisterGreeterHandlerFromEndpoint(ctx, mux, "localhost:50051", opts)
	if err != nil {
		log.Fatal("Failed to register gRPC-Gateway handler: ", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{loadTLSCerentials(cert, key)},
	}

	server := &http.Server{
		Addr:      ":8080",
		Handler:   mux,
		TLSConfig: tlsConfig,
	}
	// With TLS
	log.Println("HTTP server is running on port: 8080")
	err = server.ListenAndServeTLS(cert, key)
	if err != nil {
		log.Fatal("Failed to serve HTTP", err)
	}

	// No TLS
	// log.Println("HTTP server is running on port: 8080")
	// err = http.ListenAndServe(":8080", mux)
	// if err != nil {
	// 	log.Println("Failed to serve HTTP", err)
	// }
}

func main() {
	// Load the varialbes form embedded .env file
	loadEnvFromEmbeddedFile()
	cert := os.Getenv("CERT_FILE")
	key := os.Getenv("KEY_FILE")

	go runGRPCServer(cert, key)
	runGatewayServer(cert, key)
}
