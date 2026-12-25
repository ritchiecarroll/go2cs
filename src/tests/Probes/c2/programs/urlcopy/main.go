package main

import (
	"fmt"
	"net/http"
)

func main() {
	req, _ := http.NewRequest("GET", "http://example.org/a", nil)
	old := req.URL
	url := *req.URL
	url.Path = "/b"
	req.URL = &url
	fmt.Println(old, req.URL)
}
