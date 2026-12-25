package main

import (
	"fmt"

	ahttp "example.com/twohttp/a/http"
	bhttp "example.com/twohttp/b/http"
)

func get() error { return &ahttp.ResponseError{Code: 2} }

func main() { fmt.Println(get(), bhttp.New()) }
