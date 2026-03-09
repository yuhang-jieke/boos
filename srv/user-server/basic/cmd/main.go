package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	__ "github.com/yuhang-jieke/boos/srv/proto"
	_ "github.com/yuhang-jieke/boos/srv/user-server/basic/inits"
	"github.com/yuhang-jieke/boos/srv/user-server/handler/server"
	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 8081, "The server port")
)

// server is used to implement helloworld.GreeterServer.

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	__.RegisterEcommerceServiceServer(s, &server.Server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
