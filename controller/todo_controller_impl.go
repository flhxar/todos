package controller

import (
	"net/http"
	"strconv"

	"github.com/flhxar/todos/helper"
	"github.com/flhxar/todos/model/web"
	"github.com/flhxar/todos/service"
	"github.com/julienschmidt/httprouter"
)

type TodoControllerImpl struct {
	TodoService service.TodoService
}

func NewTodoController(todoService service.TodoService) *TodoControllerImpl {
	return &TodoControllerImpl{TodoService: todoService}
}

func (controller *TodoControllerImpl) Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	todoCreateRequest := web.TodoCreateRequest{}
	helper.ReadFromRequestBody(request, &todoCreateRequest)

	todoResponse := controller.TodoService.Create(request.Context(), todoCreateRequest)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   todoResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *TodoControllerImpl) Update(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	todoUpdateRequest := web.TodoUpdateRequest{}
	helper.ReadFromRequestBody(request, &todoUpdateRequest)

	todoId := params.ByName("todoId")
	id, err := strconv.Atoi(todoId)
	helper.PanicIfError(err)

	todoUpdateRequest.Id = id

	todoResponse := controller.TodoService.Update(request.Context(), todoUpdateRequest)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   todoResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *TodoControllerImpl) Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	todoId := params.ByName("todoId")
	id, err := strconv.Atoi(todoId)
	helper.PanicIfError(err)

	controller.TodoService.Delete(request.Context(), id)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *TodoControllerImpl) FindById(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	todoId := params.ByName("todoId")
	id, err := strconv.Atoi(todoId)
	helper.PanicIfError(err)

	todoResponse := controller.TodoService.FindById(request.Context(), id)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   todoResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *TodoControllerImpl) FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	todoResponses := controller.TodoService.FindAll(request.Context())
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   todoResponses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}
