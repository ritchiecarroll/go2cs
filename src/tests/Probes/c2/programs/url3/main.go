package main

import (
	"fmt"
	"net/http"
	"net/url"
)

func base(s string) *url.URL { u, _ := url.Parse(s); return u }

func strip(req *http.Request) {
	url := *req.URL
	url.RawQuery = ""
	req.URL = &url
}

func main() {
	req, _ := http.NewRequest("GET", base("http://example.org/a?x=1").String(), nil)
	strip(req)
	fmt.Println(req.URL)
}
