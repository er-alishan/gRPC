package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "gRPC_example/calculatorpb"

	"google.golang.org/grpc"
)

func main() {
	// Connect to server
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewCalculatorServiceClient(conn)

	// Send request
	req := &pb.AddRequest{
		Num1: 10,
		Num2: 20,
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, err := client.Add(ctx, req)
	if err != nil {
		log.Fatalf("error while calling Add RPC: %v", err)
	}

	fmt.Printf("✅ Result from server: %d\n", res.GetResult())
}
