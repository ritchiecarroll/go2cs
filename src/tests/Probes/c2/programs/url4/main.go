package main

import (
	"fmt"
	"net/http"
)

type trip func(*http.Request) string

func main() {
	var t trip = func(req *http.Request) string {
		url := *req.URL
		req.URL = &url
		req.URL.Host = "b"
		return req.URL.String()
	}
	req, _ := http.NewRequest("GET", "http://example.org/a?x=1", nil)
	r := *req
	url := *r.URL
	r.URL = &url
	fmt.Println(t(req), r.URL)
}
