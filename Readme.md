# go-protobuf

**gRPC + Protobuf Demo in Go**

This repository demonstrates a simple gRPC server and protobuf serialization/unserialization in Go using a simple `AddressBookService`.

---

## 📂 Project Structure

```
go-protobuf/
├── main.go          # Entry point, starts the gRPC server
├── server/          # gRPC service implementation
│   └── server.go
├── person.proto     # Protobuf schema
└── proto.go         # CLI tool for marshalling/unmarshalling protobuf messages
```

---

## ⚙️ Prerequisites

* Go 1.21+
* `protoc` (Protocol Buffers compiler)
* `grpcurl` (optional, for testing gRPC server)
* `google.golang.org/protobuf` Go module
* `google.golang.org/grpc` Go module

---

## 🏃 Running the gRPC Server

1. Build or run directly:

```bash
go run main.go
```

2. The server will start on port `8001`:

```
starting grpc server on port 8001
```

3. The server exposes **AddressBookService** with one RPC:

* `ListPersons(ListPersonsRequest) → ListPersonsResponse`

---

## 🔹 Testing with grpcurl

### List services:

```bash
grpcurl -plaintext localhost:8001 list
```

Expected output:

```
AddressBookService
grpc.reflection.v1alpha.ServerReflection
```

### List methods for a service:

```bash
grpcurl -plaintext localhost:8001 list AddressBookService
```

Expected output:

```
ListPersons
```

### Call `ListPersons` method:

```bash
grpcurl -plaintext -d '{}' localhost:8001 AddressBookService.ListPersons
```

Expected output:

```json
{
  "Data": ["One", "Two", "Three"]
}
```

> ⚠️ Make sure to include `-plaintext` because the server runs without TLS.

---

## 🛠 Using Protobuf Serialization (proto.go)

This tool allows you to **marshal** (write) and **unmarshal** (read) protobuf messages.

### Marshal AddressBook

```bash
go run proto.go -operation=marshal
```

* Creates a file `out.binary` containing the serialized `AddressBook` message.
* Uses a sample `Person` (`Mohamed Attar`) with phone number.

### Unmarshal AddressBook

```bash
go run proto.go -operation=unmarshal
```

* Reads `out.binary`
* Returns a `AddressBook` object in memory
* Example: you could print or inspect `book.People`.

---

## 🧰 How it works

* **gRPC Server** (`server/server.go`)
  Implements `AddressBookService` with one method: `ListPersons`.

* **main.go**
  Starts the gRPC server and enables **reflection**, allowing tools like `grpcurl` to discover services and methods.

* **person.proto**
  Defines `Person`, `AddressBook`, and the gRPC service.

* **proto.go**
  CLI for protobuf marshalling/unmarshalling using Go `proto` package.

---

## ⚡ Example Usage Workflow

1. Start gRPC server:

```bash
go run main.go
```

2. Call gRPC method using grpcurl:

```bash
grpcurl -plaintext -d '{}' localhost:8001 AddressBookService.ListPersons
```

3. Marshal an AddressBook to binary:

```bash
go run proto.go -operation=marshal
```

4. Unmarshal AddressBook from binary:

```bash
go run proto.go -operation=unmarshal
```

---

## 📝 Notes

* Reflection is enabled in the gRPC server, so `grpcurl` can auto-discover services.
* For production, remove reflection and use proto files with `grpcurl`.
* `proto.go` is a standalone CLI to test Protobuf serialization independent of gRPC.
