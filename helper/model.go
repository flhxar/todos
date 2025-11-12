package helper

import (
	"github.com/flhxar/todos/model/domain"
	"github.com/flhxar/todos/model/web"
)

func ToTodoResponse(todo domain.Todo) web.TodoResponse {
	return web.TodoResponse{
		Id:          todo.Id,
		Title:       todo.Title,
		IsCompleted: todo.IsCompleted,
	}
}

func ToTodoResponses(todos []domain.Todo) []web.TodoResponse {
	var todoResponses []web.TodoResponse
	for _, todo := range todos {
		todoResponses = append(todoResponses, ToTodoResponse(todo))
	}
	return todoResponses
}
