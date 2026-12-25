package main

import (
	"fmt"
	"net"
	"net/http"
)

func clone(req *http.Request, a net.Addr) {
	url := *req.URL
	url.Host = a.String()
	req.URL = &url
}

func main() {
	req, _ := http.NewRequest("GET", "http://example.org/a", nil)
	clone(req, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 80})
	fmt.Println(req.URL)
}
