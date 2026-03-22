package main

import (
	"fmt"
	"log"
	"os"

	"flag"

	"google.golang.org/protobuf/proto"
	"mohamedattar.top/goprotobuf/gen"
)

func runProto() {
	var operation string
	flag.StringVar(&operation, "operation", "marshal", "What do you want to do, default is Marshal")
	flag.Parse()

	if operation == "marshal" {
		marshaProto()
	} else {
		unMarshalProto()
	}
}

func marshaProto() {
	fmt.Println("Marshling...")
	person := &gen.Person{
		Id:    1,
		Name:  "Mohamed Attar",
		Email: "mohamed@gmail.com",
		Phones: []*gen.Person_PhoneNumber{
			{Number: "555-4321", Type: gen.PhoneType_PHONE_TYPE_HOME},
		},
	}

	book := &gen.AddressBook{People: []*gen.Person{}}

	book.People = append(book.People, person)
	out, err := proto.Marshal(book)

	if err != nil {
		log.Fatalln("Failed to encode address book", err)
	}

	fname:= "out.binary"

	if err := os.WriteFile(fname, out, 0644); err != nil {
		log.Fatalln("failed to write address book:", err)
	}

}
func unMarshalProto() *gen.AddressBook{
	fmt.Println("Unmarshling...")
	bytes, err := os.ReadFile("out.binary")

	if err != nil {
		log.Fatal(err)
	}

	book := &gen.AddressBook{}

	if err := proto.Unmarshal(bytes, book); err != nil {
		log.Fatal(err)
	}

	return book
}
