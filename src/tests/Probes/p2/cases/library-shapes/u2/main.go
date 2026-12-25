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

func boxes(req *http.Request) {
	list := []*http.Request{req}
	u := req.URL
	pu := &u
	(*pu).Host = "p"
	q := req.URL.Query()
	pq := &q
	pq.Set("a", "b")
	c := *list[0].URL
	c.Host = "copy"
	d := &c
	d.Path = "/d"
	n := net.Dialer{}
	pn := &n
	pn.DualStack = true
	fmt.Println(req.URL, q, c.String(), *d, pn.DualStack)
	info := req.URL.User
	pi := &info
	fmt.Println(*pi == nil)
	urls := map[string]int{}
	pm := &urls
	(*pm)["x"] = 1
	var zero = *req.URL
	pz := &zero
	pz.Host += "z"
	fmt.Println(len(urls), zero.Host)
}

func main() {
	r, err := http.NewRequest("GET", "unix://x/y", nil)
	fmt.Println(err)
	fmt.Println((&rt{}).scheme(r), net.JoinHostPort("a", "1"))
	boxes(r)
}
