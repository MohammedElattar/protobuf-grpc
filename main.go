package main

import (
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"mohamedattar.top/goprotobuf/gen"
	"mohamedattar.top/goprotobuf/server"
)

func main() {
	addressBook := server.New()
	port := 8001
	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		log.Fatalln(err)
	}

	s := grpc.NewServer()
	gen.RegisterAddressBookServiceServer(s, addressBook)

	reflection.Register(s)
	fmt.Printf("starting grpc server on port %d\n", port)
	s.Serve(lis)
}
