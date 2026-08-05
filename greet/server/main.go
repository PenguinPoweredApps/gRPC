package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/PenguinPoweredApps/gRPC/greet/proto"
)

var addr string = "0.0.0.0:50051"

type server struct {
	pb.GreetServiceServer
}

func main() {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Printf("server listening at %v", lis.Addr())

	s := grpc.NewServer()

	if err = s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}
