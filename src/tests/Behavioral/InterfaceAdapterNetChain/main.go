// The adapter conversions on real library types: a func value becomes an http.Handler (a value adapter), then a local
// interface with Handler's method set, then an http.Handler again, by both spellings; and io.Copy runs over a net.Pipe
// Conn held as a local interface and converted back to io.Reader and io.Writer.

package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
)

// Served has http.Handler's method set without embedding it: in C# neither interface inherits the other.
type Served interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

// Stream has io.ReadWriter's methods without embedding io.Reader or io.Writer.
type Stream interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
}

func main() {
	// A func value becomes an http.Handler (a value adapter), then a local interface, then an http.Handler again.
	hf := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "hello "+r.URL.Path) })
	var h http.Handler = hf
	var s Served = h
	h2 := http.Handler(s)
	var h3 http.Handler = s
	fmt.Printf("%%T: %T %T %T %T\n", h, s, h2, h3)
	_, isFunc := h2.(http.HandlerFunc)
	fmt.Println("assert func:", isFunc)
	for i, hh := range []http.Handler{h, h2, h3} {
		rec := httptest.NewRecorder()
		hh.ServeHTTP(rec, httptest.NewRequest("GET", fmt.Sprintf("/p%d", i), nil))
		fmt.Println("call:", rec.Body.String())
	}
	func() {
		defer func() { fmt.Println("compare:", recover()) }()
		fmt.Println("eq:", h2 == h)
	}()

	// A nil Handler stays nil through the local interface and back.
	var nh http.Handler
	var ns Served = nh
	fmt.Println("nil chain:", ns == nil, http.Handler(ns) == nil)

	// io.Copy over a net.Pipe Conn held as a local interface and converted back to io.Reader / io.Writer.
	c1, c2 := net.Pipe()
	var st Stream = c2
	done := make(chan string)
	go func() {
		var sb strings.Builder
		n, err := io.Copy(&sb, io.Reader(st))
		done <- fmt.Sprint(n, " ", err, " ", sb.String())
	}()
	var w io.Writer = c1
	var ws Stream = c1
	n, err := io.Copy(io.Writer(ws), strings.NewReader("over the pipe"))
	fmt.Println("copied:", n, err, w == io.Writer(c1))
	c1.Close()
	fmt.Println("received:", <-done)
	var conn net.Conn = c2
	fmt.Println("conn eq:", io.Reader(st) == io.Reader(conn))
	c2.Close()
}
