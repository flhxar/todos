package app

import (
	"net/http"

	"github.com/flhxar/todos/middleware"
)

func NewServer(authMiddleware *middleware.AuthMiddleware) *http.Server {
	server := http.Server{
		Addr:    "localhost:3000",
		Handler: authMiddleware,
	}
	return &server
}
