package router

import (
	"net/http"

	"go-observability-stack/gateway/internal/handler"
)

func SetupRoutes(userHandler *handler.UserHandler) {
	http.HandleFunc("/users/create", userHandler.CreateUser)
	http.HandleFunc("/users/get", userHandler.GetUser)
	http.HandleFunc("/users/update", userHandler.UpdateUser)
	http.HandleFunc("/users/delete", userHandler.DeleteUser)
	http.HandleFunc("/users/list", userHandler.ListUsers)
}
