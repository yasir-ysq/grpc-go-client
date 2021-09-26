package main

import (
	"context"
	"fmt"
	"log"

	"github.com/yqureshi/grpc-go-course/greet/greetpb"
	"google.golang.org/grpc"
)

func main() {
	fmt.Println("Hello I am a client")
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	defer conn.Close()
	if err != nil {
		log.Fatalf("Error occurred")
	}

	c := greetpb.NewGreetServiceClient(conn)
	doUnary(c)
}

func doUnary(c greetpb.GreetServiceClient) {
	log.Printf("Starting to do Unary RPC...")
	req := &greetpb.GreetRequest{
		Greeting: &greetpb.Greeting{
			FirstName: "Yasir",
			LastName:  "Qureshi",
		},
	}

	// fmt.Printf("Created client: %f", c)
	res, err := c.Greet(context.Background(), req)
	if err != nil {
		log.Fatalf("error while alling Greet RPC: %v", err)
	}
	log.Printf("Response from GreetServer: %v", res.Result)
}
