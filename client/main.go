package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "github.com/prithvipal/grpc-example/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const address = "localhost:50051"

func main() {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewGreeterClient(conn)
	ctx := context.Background()

	callUnary(ctx, client)
	callServerStream(ctx, client)
	callClientStream(ctx, client)
	callBidi(ctx, client)
}

// ---------------------------------------------------------------------------
// 1. Unary
// ---------------------------------------------------------------------------
func callUnary(ctx context.Context, c pb.GreeterClient) {
	log.Println("===== UNARY =====")
	resp, err := c.SayHello(ctx, &pb.HelloRequest{Name: "Prithvi"})
	if err != nil {
		log.Fatalf("Unary error: %v", err)
	}
	log.Printf("Response: %s\n\n", resp.GetMessage())
}

// ---------------------------------------------------------------------------
// 2. Server Streaming — recv in a loop until EOF
// ---------------------------------------------------------------------------
func callServerStream(ctx context.Context, c pb.GreeterClient) {
	log.Println("===== SERVER STREAMING =====")
	stream, err := c.SayHelloServerStream(ctx, &pb.HelloRequest{Name: "Prithvi"})
	if err != nil {
		log.Fatalf("ServerStream error: %v", err)
	}

	for {
		reply, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("ServerStream recv error: %v", err)
		}
		log.Printf("  ← %s", reply.GetMessage())
	}
	log.Println()
}

// ---------------------------------------------------------------------------
// 3. Client Streaming — send multiple, then CloseAndRecv
// ---------------------------------------------------------------------------
func callClientStream(ctx context.Context, c pb.GreeterClient) {
	log.Println("===== CLIENT STREAMING =====")
	stream, err := c.SayHelloClientStream(ctx)
	if err != nil {
		log.Fatalf("ClientStream error: %v", err)
	}

	names := []string{"Alice", "Bob", "Charlie", "Diana"}
	for _, name := range names {
		log.Printf("  → Sending: %s", name)
		if err := stream.Send(&pb.HelloRequest{Name: name}); err != nil {
			log.Fatalf("ClientStream send error: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
	}

	summary, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("ClientStream close error: %v", err)
	}
	log.Printf("Summary → count=%d, message=%q\n\n", summary.GetCount(), summary.GetSummary())
}

// ---------------------------------------------------------------------------
// 4. Bidirectional Streaming — send and recv concurrently
// ---------------------------------------------------------------------------
func callBidi(ctx context.Context, c pb.GreeterClient) {
	log.Println("===== BIDI STREAMING =====")
	stream, err := c.SayHelloBidi(ctx)
	if err != nil {
		log.Fatalf("Bidi error: %v", err)
	}

	// Send in a goroutine
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			reply, err := stream.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Fatalf("Bidi recv error: %v", err)
			}
			log.Printf("  ← %s", reply.GetMessage())
		}
	}()

	names := []string{"Eve", "Frank", "Grace"}
	for _, name := range names {
		log.Printf("  → Sending: %s", name)
		if err := stream.Send(&pb.HelloRequest{Name: name}); err != nil {
			log.Fatalf("Bidi send error: %v", err)
		}
		time.Sleep(400 * time.Millisecond)
	}

	// Signal we're done sending
	if err := stream.CloseSend(); err != nil {
		log.Fatalf("Bidi CloseSend error: %v", err)
	}
	<-done // wait for all responses
	log.Println()
}
