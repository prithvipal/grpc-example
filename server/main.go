package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"

	pb "github.com/prithvipal/grpc-example/proto"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
)

const port = ":50051"

type server struct {
	pb.UnimplementedGreeterServer
}

// ---------------------------------------------------------------------------
//  1. Unary RPC
//     Client sends one request, server sends one response.
//
// ---------------------------------------------------------------------------
func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("[Unary] Received: %s", req.GetName())
	return &pb.HelloReply{
		Message: fmt.Sprintf("Hello, %s!", req.GetName()),
	}, nil
}

// ---------------------------------------------------------------------------
//  2. Server Streaming RPC
//     Client sends one request, server sends a stream of responses.
//
// ---------------------------------------------------------------------------
func (s *server) SayHelloServerStream(req *pb.HelloRequest, stream pb.Greeter_SayHelloServerStreamServer) error {
	log.Printf("[ServerStream] Received: %s", req.GetName())

	greetings := []string{
		fmt.Sprintf("Hello, %s!", req.GetName()),
		fmt.Sprintf("How are you, %s?", req.GetName()),
		fmt.Sprintf("Nice to meet you, %s!", req.GetName()),
		fmt.Sprintf("Goodbye, %s!", req.GetName()),
	}

	for i, g := range greetings {
		log.Printf("[ServerStream] Sending message %d/%d", i+1, len(greetings))
		if err := stream.Send(&pb.HelloReply{Message: g}); err != nil {
			return err
		}
		time.Sleep(500 * time.Millisecond) // simulate work
	}
	return nil
}

// ---------------------------------------------------------------------------
//  3. Client Streaming RPC
//     Client sends a stream of requests, server sends one response.
//
// ---------------------------------------------------------------------------
func (s *server) SayHelloClientStream(stream pb.Greeter_SayHelloClientStreamServer) error {
	var names []string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// Client is done sending — build summary and respond.
			summary := fmt.Sprintf("Greeted: %s", strings.Join(names, ", "))
			log.Printf("[ClientStream] Done. Count=%d", len(names))
			return stream.SendAndClose(&pb.HelloSummary{
				Count:   int32(len(names)),
				Summary: summary,
			})
		}
		if err != nil {
			return err
		}
		log.Printf("[ClientStream] Received: %s", req.GetName())
		names = append(names, req.GetName())
	}
}

// ---------------------------------------------------------------------------
//  4. Bidirectional Streaming RPC
//     Both client and server send streams concurrently.
//
// ---------------------------------------------------------------------------
func (s *server) SayHelloBidi(stream pb.Greeter_SayHelloBidiServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			log.Println("[Bidi] Client closed stream")
			return nil
		}
		if err != nil {
			return err
		}
		log.Printf("[Bidi] Received: %s", req.GetName())

		reply := &pb.HelloReply{
			Message: fmt.Sprintf("Hey %s, echoing back from bidi!", req.GetName()),
		}
		if err := stream.Send(reply); err != nil {
			return err
		}
	}
}

// ---------------------------------------------------------------------------
// main
// ---------------------------------------------------------------------------
func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})

	log.Printf("gRPC server listening on %s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
