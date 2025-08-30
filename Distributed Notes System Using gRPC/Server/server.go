package main

import (
	"context"
	"fmt"
	pb "grpc-todo/todo"
	"log"
	"net"
	"sync"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedTodoServiceServer
	mu sync.Mutex
	tasks []*pb.Task
	id int32
}
// AddTask implementation
func (s *server) AddTask(ctx context.Context, req *pb.AddTaskRequest) (*pb.AddTaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.id++
	task := &pb.Task{
		Id:        s.id,
		Title:     req.Title,
		Completed: false,
	}
	s.tasks = append(s.tasks, task)

	return &pb.AddTaskResponse{Task: task}, nil
}

// ListTasks implementation
func (s *server) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return &pb.ListTasksResponse{Tasks: s.tasks}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("❌ failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterToDoServiceServer(grpcServer, &server{})

	fmt.Println("🚀 gRPC Server running on port 50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("❌ failed to serve: %v", err)
	}
}
