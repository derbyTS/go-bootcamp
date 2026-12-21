package main

import (
	"context"
	"log"
	"time"

	pb "simplegrpcclient/proto/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalln(err)
	}

	defer conn.Close()

	client := pb.NewCalculateServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)

	defer cancel()

	req := pb.AddRequest{
		A: 10,
		B: 20,
	}

	res, err := client.Add(ctx, &req)
	if err != nil {
		log.Fatalln("Could not add: ", err)
	}

	log.Println("Sum: ", res.Sum)
}
