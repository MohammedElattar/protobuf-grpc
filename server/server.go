// Package server
package server

import (
	"context"
	"fmt"

	"mohamedattar.top/goprotobuf/gen"
)

type addressbookServer struct {
	gen.UnimplementedAddressBookServiceServer
}

func New() *addressbookServer{
	return &addressbookServer{}
}

func(ab *addressbookServer) ListPersons(ctx context.Context, req *gen.ListPersonsRequest)(*gen.ListPersonsResponse, error) {
	fmt.Println("Persons listed")

	return &gen.ListPersonsResponse{Data: []string{"One", "Two", "Three"}}, nil
}
