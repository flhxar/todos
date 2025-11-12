package test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/flhxar/todos/app"
	"github.com/flhxar/todos/controller"
	"github.com/flhxar/todos/helper"
	"github.com/flhxar/todos/middleware"
	"github.com/flhxar/todos/model/domain"
	"github.com/flhxar/todos/repository"
	"github.com/flhxar/todos/service"
	"github.com/stretchr/testify/assert"

	_ "github.com/go-sql-driver/mysql"
)

func setupDB() *sql.DB {
	db, err := sql.Open("mysql", "root@tcp(localhost:3306)/todo_api_test")
	helper.PanicIfError(err)

	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(20)
	db.SetConnMaxIdleTime(10 * time.Minute)
	db.SetConnMaxLifetime(60 * time.Minute)

	return db
}

func setupRouter(db *sql.DB) http.Handler {
	todoRepositoryImpl := repository.NewTodoRepository()
	validate := app.NewValidator()
	todoServiceImpl := service.NewTodoService(todoRepositoryImpl, db, validate)
	todoControllerImpl := controller.NewTodoController(todoServiceImpl)
	router := app.NewRouter(todoControllerImpl)
	authMiddleware := middleware.NewAuthMiddleware(router)

	return authMiddleware
}

func truncateTodo(db *sql.DB) {
	db.Exec("TRUNCATE todo")
}

func TestCreateTodoSuccess(t *testing.T) {
	db := setupDB()
	truncateTodo(db)
	router := setupRouter(db)

	requestBody := strings.NewReader(`{"title": "Task"}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:3000/api/todos", requestBody)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 200, int(responseBody["code"].(float64)))
	assert.Equal(t, "OK", responseBody["status"])
	assert.Equal(t, "Task", responseBody["data"].(map[string]interface{})["title"])

}

func TestCreateTodoFailed(t *testing.T) {
	db := setupDB()
	truncateTodo(db)
	router := setupRouter(db)

	requestBody := strings.NewReader(`{"title": ""}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:3000/api/todos", requestBody)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 400, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 400, int(responseBody["code"].(float64)))
	assert.Equal(t, "BAD REQUEST", responseBody["status"])

}

func TestUpdateTodoSuccess(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	tx, _ := db.Begin()
	todoRepository := repository.NewTodoRepository()
	todo := todoRepository.Save(context.Background(), tx, domain.Todo{
		Title: "Task 1",
	})
	tx.Commit()

	router := setupRouter(db)

	requestBody := strings.NewReader(`{"title": "Task 1 Updated"}`)
	request := httptest.NewRequest(http.MethodPut, "http://localhost:3000/api/todos/"+strconv.Itoa(todo.Id), requestBody)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 200, int(responseBody["code"].(float64)))
	assert.Equal(t, "OK", responseBody["status"])
	assert.Equal(t, todo.Id, int((responseBody["data"].(map[string]interface{})["id"].(float64))))
	assert.Equal(t, "Task 1 Updated", responseBody["data"].(map[string]interface{})["title"])
}

func TestUpdateTodoFailed(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	tx, _ := db.Begin()
	todoRepository := repository.NewTodoRepository()
	todo := todoRepository.Save(context.Background(), tx, domain.Todo{
		Title: "Task 1",
	})
	tx.Commit()

	router := setupRouter(db)

	requestBody := strings.NewReader(`{"is_completed": true}`)
	request := httptest.NewRequest(http.MethodPut, "http://localhost:3000/api/todos/"+strconv.Itoa(todo.Id), requestBody)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 400, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 400, int(responseBody["code"].(float64)))
	assert.Equal(t, "BAD REQUEST", responseBody["status"])
}

func TestGetTodoSuccess(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	tx, _ := db.Begin()
	todoRepository := repository.NewTodoRepository()
	todo := todoRepository.Save(context.Background(), tx, domain.Todo{
		Title: "Task 1",
	})
	tx.Commit()

	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/api/todos/"+strconv.Itoa(todo.Id), nil)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 200, int(responseBody["code"].(float64)))
	assert.Equal(t, "OK", responseBody["status"])
	assert.Equal(t, todo.Id, int((responseBody["data"].(map[string]interface{})["id"].(float64))))
	assert.Equal(t, "Task 1", responseBody["data"].(map[string]interface{})["title"])
}

func TestGetTodoFailed(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/api/todos/404", nil)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 404, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 404, int(responseBody["code"].(float64)))
	assert.Equal(t, "NOT FOUND", responseBody["status"])
}

func TestDeleteTodoSuccess(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	tx, _ := db.Begin()
	todoRepository := repository.NewTodoRepository()
	todo := todoRepository.Save(context.Background(), tx, domain.Todo{
		Title: "Task 1",
	})
	tx.Commit()

	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodDelete, "http://localhost:3000/api/todos/"+strconv.Itoa(todo.Id), nil)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 200, int(responseBody["code"].(float64)))
	assert.Equal(t, "OK", responseBody["status"])
}

func TestDeleteTodoFailed(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodDelete, "http://localhost:3000/api/todos/404", nil)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 404, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 404, int(responseBody["code"].(float64)))
	assert.Equal(t, "NOT FOUND", responseBody["status"])
}

func TestGetTodoListSuccess(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	tx, _ := db.Begin()
	todoRepository := repository.NewTodoRepository()
	todo1 := todoRepository.Save(context.Background(), tx, domain.Todo{
		Title: "Task 1",
	})
	todo2 := todoRepository.Save(context.Background(), tx, domain.Todo{
		Title: "Task 2",
	})
	tx.Commit()

	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/api/todos", nil)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-KEY", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	todos := responseBody["data"].([]interface{})
	todoResponse1 := todos[0].(map[string]interface{})
	todoResponse2 := todos[1].(map[string]interface{})

	assert.Equal(t, 200, int(responseBody["code"].(float64)))
	assert.Equal(t, "OK", responseBody["status"])

	assert.Equal(t, todo1.Id, int((todoResponse1["id"].(float64))))
	assert.Equal(t, "Task 1", todoResponse1["title"])

	assert.Equal(t, todo2.Id, int((todoResponse2["id"].(float64))))
	assert.Equal(t, "Task 2", todoResponse2["title"])
}

func TestUnauthorized(t *testing.T) {
	db := setupDB()
	truncateTodo(db)

	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/api/todos/404", nil)
	request.Header.Set("X-API-KEY", "SALAH")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 401, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)

	assert.Equal(t, 401, int(responseBody["code"].(float64)))
	assert.Equal(t, "UNAUTHORIZED", responseBody["status"])
}
