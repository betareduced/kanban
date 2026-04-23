package main

import (
	"context"
	"log"
	"log/slog"

	taskpb "github.com/betareduced/proto/go/example/kanban/task/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	conn, err := grpc.NewClient("localhost:9999", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	taskClient := taskpb.NewTaskServiceClient(conn)

	resp, err := taskClient.CreateTask(context.Background(), &taskpb.CreateTaskRequest{
		Name: new("New Todo"),
		Desc: new("Todo description"),
	})
	if err != nil {
		return err
	}

	l := slog.Default()

	jv, err := protojson.Marshal(resp)
	if err != nil {
		return err
	}

	l.Info("response", "body", string(jv))

	return nil
}
