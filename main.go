package main

import (
	"github.com/flhxar/todos/helper"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	server := InitializedServer()

	err := server.ListenAndServe()
	helper.PanicIfError(err)

}
