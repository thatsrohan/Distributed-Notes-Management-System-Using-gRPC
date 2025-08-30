package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "grpc-todo/todo"

	"google.golang.org/grpc"
)

func main() {
	// Connect to server
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewToDoServiceClient(conn)

	// Add Task
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	addRes, err := client.AddTask(ctx, &pb.AddTaskRequest{Title: "Learn gRPC"})
	if err != nil {
		log.Fatalf("❌ could not add task: %v", err)
	}
	fmt.Printf("✅ Added Task: %v\n", addRes.Task)

	// List Tasks
	listRes, err := client.ListTasks(ctx, &pb.ListTasksRequest{})
	if err != nil {
		log.Fatalf("❌ could not list tasks: %v", err)
	}
	fmt.Println("📋 Task List:")
	for _, t := range listRes.Tasks {
		fmt.Printf(" - [%v] %s\n", t.Id, t.Title)
	}
}