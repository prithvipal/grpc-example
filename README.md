# gRPC All Methods — Go

Complete example of all four gRPC method types in Go.

## Method Types

| # | Type | Request | Response | Use Case |
|---|------|---------|----------|----------|
| 1 | **Unary** | Single | Single | Classic request-response (fetch user, create order) |
| 2 | **Server Streaming** | Single | Stream | Server pushes multiple results (search results, feed, logs) |
| 3 | **Client Streaming** | Stream | Single | Client sends batch, server aggregates (file upload, metrics) |
| 4 | **Bidi Streaming** | Stream | Stream | Full-duplex (chat, real-time sync, collaborative editing) |

## Prerequisites

```bash
# protoc compiler
brew install protobuf         # macOS
# or: apt install -y protobuf-compiler   # Ubuntu

# Go plugins for protoc
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Ensure $GOPATH/bin is in your PATH
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Run

```bash
# 1. Generate Go code from proto
make proto

# 2. Terminal 1 — start server
make run-server

# 3. Terminal 2 — run client
make run-client
```

## Expected Output (client)

```
===== UNARY =====
Response: Hello, Prithvi!

===== SERVER STREAMING =====
  ← Hello, Prithvi!
  ← How are you, Prithvi?
  ← Nice to meet you, Prithvi!
  ← Goodbye, Prithvi!

===== CLIENT STREAMING =====
  → Sending: Alice
  → Sending: Bob
  → Sending: Charlie
  → Sending: Diana
Summary → count=4, message="Greeted: Alice, Bob, Charlie, Diana"

===== BIDI STREAMING =====
  → Sending: Eve
  ← Hey Eve, echoing back from bidi!
  → Sending: Frank
  ← Hey Frank, echoing back from bidi!
  → Sending: Grace
  ← Hey Grace, echoing back from bidi!
```

## Project Structure

```
.
├── proto/
│   └── greeter.proto      # Service definition (all 4 method types)
├── server/
│   └── main.go            # Server implementations
├── client/
│   └── main.go            # Client calling all 4 methods
├── go.mod
├── Makefile
└── README.md
```
