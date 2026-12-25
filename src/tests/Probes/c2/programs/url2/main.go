package main

import (
	"fmt"
	"net/http"
)

func strip(req *http.Request) {
	url := *req.URL
	url.RawQuery = ""
	req.URL = &url
}

func main() {
	req, _ := http.NewRequest("GET", "http://example.org/a?x=1", nil)
	strip(req)
	fmt.Println(req.URL)
}
