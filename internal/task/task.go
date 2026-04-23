package task

import (
	"context"
	"time"

	wktpb "github.com/betareduced/proto/go/common/wkt/v1"
	taskpb "github.com/betareduced/proto/go/example/kanban/task/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ taskpb.TaskServiceServer = new(Service)

type Service struct{}

func (s *Service) CreateTask(_ context.Context, req *taskpb.CreateTaskRequest) (*taskpb.CreateTaskResponse, error) {
	now := time.Now()
	t := &taskpb.Task{
		Id:     new(uuid.NewString()),
		Name:   new(req.GetName()),
		Desc:   new(req.GetDesc()),
		Status: new(taskpb.Status_BACKLOG),
		Timestamps: &wktpb.RecordTimestamps{
			CreatedAt: timestamppb.New(now),
			UpdatedAt: timestamppb.New(now),
			DeletedAt: nil,
		},
	}

	resp := &taskpb.CreateTaskResponse{
		Task: t,
	}
	return resp, nil
}
