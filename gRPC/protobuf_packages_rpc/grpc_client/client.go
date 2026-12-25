package main

import (
	"context"
	"log"
	"time"

	pb "simplegrpcclient/proto/gen"
	farewellpb "simplegrpcclient/proto/gen/farewell"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/metadata"
)

func main() {
	cert := "cert.pem"

	credentials, err := credentials.NewClientTLSFromFile(cert, "")
	if err != nil {
		log.Fatalln("Failed to load credentials", err)
		return
	}

	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(credentials),
		// grpc.WithDefaultCallOptions(grpc.UseCompressor(gzip.Name)), // We can do thos so all grpc will use gzip
	)
	if err != nil {
		log.Fatalln(err)
	}

	defer conn.Close()

	client := pb.NewCalculateServiceClient(conn)
	client1 := pb.NewGreetServiceClient(conn)
	// fwClient := farewellpb.NewAufwiedershenServiceClient(conn)
	fwClient := pb.NewBidFarewellClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)

	defer cancel()

	req := &pb.AddRequest{
		A: 10,
		B: 20,
	}

	md := metadata.Pairs(
		"authorization",
		"Bearer=dkaljdioqwuoiwu",
		"otherparamtest",
		"test",
	) // Remember the key normalization makes the key lowercase
	ctx = metadata.NewOutgoingContext(ctx, md)
	var responseHeader metadata.MD
	var resTrailer metadata.MD
	res, err := client.Add(
		ctx,
		req,
		grpc.UseCompressor(gzip.Name),
		grpc.Header(&responseHeader),
		grpc.Trailer(&resTrailer),
	)
	if err != nil {
		log.Fatalln("Could not add: ", err)
	}
	log.Println("header: ", responseHeader)
	log.Printf("raw headers: %#v\n", map[string][]string(responseHeader))
	log.Println("testheader value1: ", responseHeader["key1"][0])
	log.Println("testheader value2: ", responseHeader["key2"][0])
	// Takenote: Trailers exist for information that is only known after the handler runs

	log.Println("resTrailer: ", resTrailer)
	log.Printf("raw trailer: %#v\n", map[string][]string(resTrailer))
	log.Println("resTrailer with key: ", resTrailer["testtrailer1"][0])

	req1 := &pb.HelloRequest{
		Name: "John",
	}
	res1, err := client1.Greet(ctx, req1)
	if err != nil {
		log.Fatalln("Could not greet: ", err)
	}

	resAddFromGreeter, err := client1.Add(ctx, req1)
	if err != nil {
		log.Fatalln("Could not Add: ", err)
	}

	reqGoodBye := &farewellpb.GoodbyeRequest{
		Name: "Jane",
	}

	resFw, err := fwClient.BidGoodBye(ctx, reqGoodBye)
	if err != nil {
		log.Fatalln("Could not goodbye: ", err)
	}

	log.Println("Sum: ", res.Sum)
	log.Println("Greet message: ", res1.Message)
	log.Println("***Greet message from second Add: ***", resAddFromGreeter.Message)
	log.Println("Goodbye message: ", resFw.Message)
	// state := conn.GetState()
	// log.Println(state)
}
