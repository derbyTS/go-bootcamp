package main

import (
	"context"
	"grpcstreamclient/proto/gen"
	"io"
	"log"
	"sync"
	"time"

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

	client := mainpb.NewCalculatorClient(conn)

	ctx := context.Background()

	// -------- Server side stream starts
	req := &mainpb.FibonacciRequest{
		N: 10,
	}

	stream, err := client.GenerateFibonacci(ctx, req)
	if err != nil {
		log.Fatalln("Error calling GenerateFibonacci func: ", err)
	}

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			log.Println("End of line")
			break
		}
		if err != nil {
			log.Fatalln("Error in stream recv: ", err)
		}
		log.Println("Receiving Fibonacci Number: ", resp.GetNumber())
	}
	// -------- Server side stream ends

	// -------- Client side stream starts
	stream1, err := client.SendNumbers(ctx)
	if err != nil {
		log.Fatalln("Error in stream SendNumbers: ", err)
	}

	for num := range 9 {
		log.Println("Sending number: ", num)
		err = stream1.Send(&mainpb.NumberRequest{
			Number: int32(num),
		})
		if err != nil {
			log.Fatalln("Error sending number: ", err)
		}
		time.Sleep(time.Second)
	}

	res, err := stream1.CloseAndRecv()
	if err != nil {
		log.Fatalln("Error receiving response: ", err)
	}
	log.Println("SUM: ", res.Sum)
	// -------- Client side stream ends

	// -------- Bidirectional stream stream starts
	chatStreams, err := client.Chat(ctx)
	if err != nil {
		log.Fatalln("Error creating chat: ", err)
	}

	var wg sync.WaitGroup
	// waitc := make(chan struct{})
	// send messages in goroutine
	wg.Go(func() { // If we are using WaitGroup
		// go func() {
		messages := []string{"Hello", "How are you", "Goodbye"}
		for _, message := range messages {
			log.Println("Sending message: ", message)
			err := chatStreams.Send(&mainpb.ChatMessage{
				Message: message,
			})
			if err != nil {
				log.Fatalln("Error sending chat: ", err)
			}
			time.Sleep(time.Second)
		}
		chatStreams.CloseSend()
	})

	// receive messages in goroutine
	wg.Go(func() { // If we are using WaitGroup
		// go func() {
		for {
			res, err := chatStreams.Recv()
			if err == io.EOF {
				log.Println("End of line")
				break
			}
			if err != nil {
				log.Fatalln("Error in stream recv: ", err)
			}
			log.Println("Receiving chat message: ", res.GetMessage())
		}
		// close(waitc)
	})
	// <-waitc
	wg.Wait()
}
