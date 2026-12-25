package main

import (
	"errors"
	"fmt"
	"io"
	"sync"
)

type res struct{ n string }

func (r *res) Close() error { fmt.Println("close", r.n); return nil }

type file struct{ name string }

func (f file) Close() { fmt.Println("close", f.name) }

func open(fail bool) (io.Closer, error) {
	if fail {
		return nil, errors.New("open failed")
	}
	return &res{"r"}, nil
}

func commit() { fmt.Println("committed") }

func try(name string, f func()) {
	defer func() { fmt.Println(name, "=>", recover()) }()
	f()
}

type holder struct {
	c  io.Closer
	mu sync.Locker
	fn func()
	f  *file
}

func main() {
	try("nil iface", func() {
		c, err := open(true)
		defer c.Close()
		if err != nil {
			fmt.Println("handled", err)
			return
		}
	})
	try("nil iface side effect", func() {
		var h holder
		defer h.mu.Unlock()
		commit()
	})
	try("field iface", func() {
		var h holder
		defer h.c.Close()
		commit()
	})
	try("nil func", func() {
		var h holder
		defer h.fn()
		commit()
	})
	try("nil ptr value recv", func() {
		var h holder
		defer h.f.Close()
		commit()
	})
	try("iface with args", func() {
		var w io.Writer
		defer w.Write([]byte("x"))
		commit()
	})
	try("typed nil", func() {
		var r *res
		var c io.Closer = r
		defer c.Close()
		commit()
	})
	try("reassigned", func() {
		var c io.Closer = &res{"one"}
		defer c.Close()
		c = &res{"two"}
		commit()
	})
	try("reassigned nil", func() {
		var c io.Closer = &res{"one"}
		defer c.Close()
		c = nil
		commit()
	})
	try("loop", func() {
		for _, n := range []string{"a", "b"} {
			var c io.Closer = &res{n}
			defer c.Close()
		}
		commit()
	})
	try("field reassigned", func() {
		h := &holder{c: &res{"one"}, fn: commit, f: &file{"f1"}}
		defer h.c.Close()
		defer h.fn()
		defer h.f.Close()
		h.c = nil
		h.fn = nil
		h.f = nil
	})
	try("map elem", func() {
		m := map[string]io.Closer{"a": &res{"ma"}}
		defer m["a"].Close()
		delete(m, "a")
	})
	try("map miss", func() {
		m := map[string]io.Closer{}
		defer m["a"].Close()
		commit()
	})
	try("slice elem", func() {
		s := []io.Closer{&res{"s0"}}
		defer s[0].Close()
		s[0] = &res{"s1"}
	})
	try("err iface", func() {
		var e error
		defer e.Error()
		commit()
	})
}
