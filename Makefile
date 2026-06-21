.PHONY: proto build run-server run-client clean

# Generate Go code from .proto
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       proto/greeter.proto

# Fetch dependencies
deps:
	go mod tidy

# Build both binaries
build: deps
	go build -o bin/server ./server
	go build -o bin/client ./client

# Run server (terminal 1)
run-server:
	go run ./server

# Run client (terminal 2)
run-client:
	go run ./client

clean:
	rm -rf bin/
