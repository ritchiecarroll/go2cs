package main

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

type rt struct{ *http.Transport }

func (u *rt) scheme(req *http.Request) string {
	url := *req.URL
	req.URL = &url
	req.URL.Scheme = strings.Replace(req.URL.Scheme, "unix", "http", 1)
	return req.URL.String()
}

func main() {
	r, err := http.NewRequest("GET", "unix://x/y", nil)
	fmt.Println(err)
	fmt.Println((&rt{}).scheme(r), net.JoinHostPort("a", "1"))
}
