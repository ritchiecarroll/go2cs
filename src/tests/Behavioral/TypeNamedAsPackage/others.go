package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// Types named as packages that the program reaches only through others.
type (
	url  string
	io   interface{ Close() error }
	user struct {
		io
		at time.Time
	}
	sync int
)

func addr(r *http.Request) (any, url) { return r.URL.Path, url(r.URL.Host) }

func walk() map[string]os.FileMode {
	m := map[string]os.FileMode{}
	m["d"] = os.ModeDir
	return m
}

func modes(f func(os.FileInfo) os.FileMode, fi ...os.FileInfo) (out []os.FileMode) {
	for _, x := range fi {
		out = append(out, f(x))
	}
	return
}

func (s sync) add(n sync) sync { return s + n }

func others() {
	r, _ := http.NewRequest("GET", "http://h/p", nil)
	fmt.Println(addr(r))
	fi, _ := os.Stat(".")
	fmt.Println(walk(), modes(func(fi os.FileInfo) os.FileMode { return fi.Mode().Type() }, fi, fi), sync(1).add(2))
	var c io = r.Body
	u := user{io: c}
	fmt.Println(u.io == nil, u.at.IsZero(), r.URL)
	b := r.Body
	fmt.Printf("%T %T\n", b, fi.Mode())
	x := r.URL
	x.Path = "/q"
	var hook func(*http.Request) = func(r *http.Request) { fmt.Println(r.URL.String()) }
	hook(r)
}
