package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"

	pb "draft1/draft1/pb"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	c := pb.NewUserServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Create
	createResp, err := c.CreateUser(ctx, &pb.CreateUserRequest{Name: "Alice", Email: "alice@example.com"})
	if err != nil {
		log.Fatalf("CreateUser error: %v", err)
	}
	fmt.Printf("Created user: %v\n", createResp.User)

	// Get
	getResp, err := c.GetUser(ctx, &pb.GetUserRequest{Id: createResp.User.Id})
	if err != nil {
		log.Fatalf("GetUser error: %v", err)
	}
	fmt.Printf("Got user: %v\n", getResp.User)

	// Update
	updateResp, err := c.UpdateUser(ctx, &pb.UpdateUserRequest{Id: createResp.User.Id, Name: "Alice G", Email: "aliceg@example.com"})
	if err != nil {
		log.Fatalf("UpdateUser error: %v", err)
	}
	fmt.Printf("Updated user: %v\n", updateResp.User)

	// List
	listResp, err := c.ListUsers(ctx, &pb.ListUsersRequest{})
	if err != nil {
		log.Fatalf("ListUsers error: %v", err)
	}
	fmt.Printf("List: %v users\n", len(listResp.Users))

	// Delete
	_, err = c.DeleteUser(ctx, &pb.DeleteUserRequest{Id: createResp.User.Id})
	if err != nil {
		log.Fatalf("DeleteUser error: %v", err)
	}
	fmt.Println("Deleted user")

	// Verify delete
	_, err = c.GetUser(ctx, &pb.GetUserRequest{Id: createResp.User.Id})
	if err != nil {
		fmt.Printf("Expected error after delete: %v\n", err)
	}
}
