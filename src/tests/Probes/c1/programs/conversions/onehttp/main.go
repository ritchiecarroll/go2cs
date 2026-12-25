package main

import (
	"fmt"

	ahttp "example.com/onehttp/a/http"
)

func get() error { return &ahttp.ResponseError{Code: 2} }

func main() { fmt.Println(get()) }
