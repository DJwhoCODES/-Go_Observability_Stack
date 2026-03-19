package handler

import (
	"context"

	"go-observability-stack/proto/userpb"
	"go-observability-stack/user-service/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	userpb.UnimplementedUserServiceServer
	service *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{service: s}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	if req.Name == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "name and email are required")
	}

	user := h.service.Create(req.Name, req.Email, req.Age)
	return &userpb.CreateUserResponse{User: user}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user id is required")
	}

	user, ok := h.service.Get(req.Id)
	if !ok {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &userpb.GetUserResponse{User: user}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *userpb.UpdateUserRequest) (*userpb.UpdateUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user id is required")
	}

	user, ok := h.service.Update(req.Id, req.Name, req.Email, req.Age)
	if !ok {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &userpb.UpdateUserResponse{User: user}, nil
}

func (h *UserHandler) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.DeleteUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user id is required")
	}

	ok := h.service.Delete(req.Id)
	if !ok {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &userpb.DeleteUserResponse{Message: "deleted"}, nil
}

func (h *UserHandler) ListUsers(ctx context.Context, req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	users := h.service.List()

	// Optional: handle empty case explicitly
	if len(users) == 0 {
		return &userpb.ListUsersResponse{Users: users}, nil
	}

	return &userpb.ListUsersResponse{Users: users}, nil
}
