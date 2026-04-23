package main

import (
	"log"
	"net"

	"github.com/betareduced/kanban/internal/task"
	taskpb "github.com/betareduced/proto/go/example/kanban/task/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := "localhost:9999"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	srv := grpc.NewServer(
		grpc.Creds(insecure.NewCredentials()),
	)

	taskpb.RegisterTaskServiceServer(srv, &task.Service{})
	log.Printf("server listening on %s", addr)
	return srv.Serve(ln)
}
