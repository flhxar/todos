//go:build wireinject
// +build wireinject

package main

import (
	"net/http"

	"github.com/flhxar/todos/app"
	"github.com/flhxar/todos/controller"
	"github.com/flhxar/todos/middleware"
	"github.com/flhxar/todos/repository"
	"github.com/flhxar/todos/service"
	"github.com/google/wire"
	"github.com/julienschmidt/httprouter"
)

var todoSet = wire.NewSet(
	repository.NewTodoRepository,
	wire.Bind(new(repository.TodoRepository), new(*repository.TodoRepositoryImpl)),
	service.NewTodoService,
	wire.Bind(new(service.TodoService), new(*service.TodoServiceImpl)),
	controller.NewTodoController,
	wire.Bind(new(controller.TodoController), new(*controller.TodoControllerImpl)),
)

func InitializedServer() *http.Server {
	wire.Build(
		app.NewDB,
		app.NewValidator,
		todoSet,
		app.NewRouter,
		wire.Bind(new(http.Handler), new(*httprouter.Router)),
		middleware.NewAuthMiddleware,
		app.NewServer,
	)
	return nil
}
