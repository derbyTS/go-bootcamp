package main

import (
	"bufio"
	"fmt"
	"grpcstreams/proto/gen"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	// "google.golang.org/grpc/reflection"
)

type server struct {
	mainpb.UnimplementedCalculatorServer
}

func (s *server) GenerateFibonacci(
	req *mainpb.FibonacciRequest,
	stream mainpb.Calculator_GenerateFibonacciServer,
) error {
	n := req.N
	a, b := 0, 1

	for i := 0; i < int(n); i++ {
		err := stream.Send(&mainpb.FibonacciResponse{
			Number: int32(a),
		})
		if err != nil {
			return err
		}
		log.Println("Sending Fibonacci Response: ", a)
		a, b = b, a+b
		time.Sleep(time.Second)
	}

	return nil
}

func (s *server) SendNumbers(stream mainpb.Calculator_SendNumbersServer) error {
	var sum int32
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			log.Println("End of line")
			return stream.SendAndClose(&mainpb.NumberResponse{
				Sum: sum,
			})
		}
		if err != nil {
			return err
		}
		log.Println("Receiving number from client: ", req.GetNumber())
		sum += req.GetNumber()
	}
}

func (s *server) Chat(stream mainpb.Calculator_ChatServer) error {
	reader := bufio.NewReader(os.Stdin)
	for {
		// Receiving data/message from stream
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalln(err)
		}
		log.Println("Received Message: ", req.GetMessage())

		// Read input string from terminal
		fmt.Print("Enter response: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Println(err)
		}

		input = strings.TrimSpace(input)

		// Sending data/message from stream
		response := &mainpb.ChatMessage{
			Message: input,
		}
		err = stream.Send(response)
		if err != nil {
			return err
		}

	}
	fmt.Println("Returning control")
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalln(err)
	}

	grpcServer := grpc.NewServer()
	mainpb.RegisterCalculatorServer(grpcServer, &server{})

	// Enable reflection
	// Takenote: Disable it in production - it's for testing purposes only
	// reflection.Register(grpcServer)

	err = grpcServer.Serve(lis)
	if err != nil {
		log.Fatalln(err)
	}
}
