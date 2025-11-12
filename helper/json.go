package helper

import (
	"encoding/json"
	"net/http"

	"github.com/flhxar/todos/model/web"
)

func ReadFromRequestBody(request *http.Request, result interface{}) {
	decoder := json.NewDecoder(request.Body)
	err := decoder.Decode(&result)
	PanicIfError(err)
}

func WriteToResponseBody(writer http.ResponseWriter, response web.WebResponse) {
	writer.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(writer)
	err := encoder.Encode(response)
	PanicIfError(err)
}
