package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "draft1/draft1/pb"

	"github.com/google/uuid"
)

type userStore struct {
	mu    sync.RWMutex
	users map[string]*pb.User
	// optional counter if you prefer numeric IDs:
	_ uint64
}

func newUserStore() *userStore {
	return &userStore{
		users: make(map[string]*pb.User),
	}
}

func (s *userStore) create(u *pb.User) (*pb.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if u.Id == "" {
		u.Id = uuid.NewString()
	}
	if _, exists := s.users[u.Id]; exists {
		return nil, errors.New("id already exists")
	}
	// clone to avoid external mutation
	c := *u
	s.users[u.Id] = &c
	return &c, nil
}

func (s *userStore) get(id string) (*pb.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return nil, errors.New("not found")
	}
	c := *u
	return &c, nil
}

func (s *userStore) update(u *pb.User) (*pb.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.users[u.Id]
	if !ok {
		return nil, errors.New("not found")
	}
	// update fields
	existing.Name = u.Name
	existing.Email = u.Email
	c := *existing
	return &c, nil
}

func (s *userStore) delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return errors.New("not found")
	}
	delete(s.users, id)
	return nil
}

func (s *userStore) list() []*pb.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*pb.User, 0, len(s.users))
	for _, u := range s.users {
		c := *u
		out = append(out, &c)
	}
	return out
}

// Server implementing pb.UserServiceServer
type server struct {
	pb.UnimplementedUserServiceServer
	store *userStore
}

func newServer() *server {
	return &server{
		store: newUserStore(),
	}
}

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	if req.Name == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "name and email required")
	}
	u := &pb.User{
		Name:  req.Name,
		Email: req.Email,
	}
	created, err := s.store.create(u)
	if err != nil {
		return nil, status.Error(codes.AlreadyExists, err.Error())
	}
	return &pb.CreateUserResponse{User: created}, nil
}

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	u, err := s.store.get(req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return &pb.GetUserResponse{User: u}, nil
}

func (s *server) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	u := &pb.User{
		Id:    req.Id,
		Name:  req.Name,
		Email: req.Email,
	}
	updated, err := s.store.update(u)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return &pb.UpdateUserResponse{User: updated}, nil
}

func (s *server) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	if err := s.store.delete(req.Id); err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return &pb.DeleteUserResponse{}, nil
}

func (s *server) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	users := s.store.list()
	return &pb.ListUsersResponse{Users: users}, nil
}

func main() {
	addr := ":50051"
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, newServer())
	fmt.Printf("gRPC server listening on %s\n", addr)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
