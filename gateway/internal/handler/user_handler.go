package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"go-observability-stack/gateway/internal/client"
	"go-observability-stack/proto/userpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	client *client.UserClient
}

func NewUserHandler(c *client.UserClient) *UserHandler {
	return &UserHandler{client: c}
}

func grpcToHTTPStatus(code codes.Code) int {
	switch code {
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	case codes.PermissionDenied:
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req userpb.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	res, err := h.client.Client.CreateUser(context.Background(), &req)
	if err != nil {
		st, _ := status.FromError(err)
		http.Error(w, st.Message(), grpcToHTTPStatus(st.Code()))
		return
	}

	json.NewEncoder(w).Encode(res)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	res, err := h.client.Client.GetUser(context.Background(), &userpb.GetUserRequest{
		Id: id,
	})
	if err != nil {
		st, _ := status.FromError(err)
		http.Error(w, st.Message(), grpcToHTTPStatus(st.Code()))
		return
	}

	json.NewEncoder(w).Encode(res)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	var req userpb.UpdateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	res, err := h.client.Client.UpdateUser(context.Background(), &req)
	if err != nil {
		st, _ := status.FromError(err)
		http.Error(w, st.Message(), grpcToHTTPStatus(st.Code()))
		return
	}

	json.NewEncoder(w).Encode(res)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	res, err := h.client.Client.DeleteUser(context.Background(), &userpb.DeleteUserRequest{
		Id: id,
	})
	if err != nil {
		st, _ := status.FromError(err)
		http.Error(w, st.Message(), grpcToHTTPStatus(st.Code()))
		return
	}

	json.NewEncoder(w).Encode(res)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	res, err := h.client.Client.ListUsers(context.Background(), &userpb.ListUsersRequest{})
	if err != nil {
		st, _ := status.FromError(err)
		http.Error(w, st.Message(), grpcToHTTPStatus(st.Code()))
		return
	}

	json.NewEncoder(w).Encode(res)
}
