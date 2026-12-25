package main

import (
	"fmt"
	"net/http"
)

type do func(req *http.Request) (*http.Response, error)

var hook = func(fn do) do { return fn }

func Do(r *http.Request) (*http.Response, error) { return hook(http.DefaultClient.Do)(r) }

func main() {
	r, err := hook(func(*http.Request) (*http.Response, error) { return &http.Response{StatusCode: 7}, nil })(nil)
	fmt.Println(r.StatusCode, err)
}
