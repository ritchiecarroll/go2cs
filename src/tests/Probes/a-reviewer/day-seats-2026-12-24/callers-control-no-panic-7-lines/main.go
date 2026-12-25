// No panic here: what runtime.Callers lists through a method value, and the lines of closures that hold one return
// statement on a line of its own. A control for the panic programs.
package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

func base(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[i+1:]
		}
	}
	return path
}

func where() string {
	pcs := make([]uintptr, 64)
	n := runtime.Callers(2, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	var parts []string
	for {
		f, more := fr.Next()
		if base(f.File) == "main.go" {
			parts = append(parts, strings.TrimPrefix(f.Function, "main.")+":"+strconv.Itoa(f.Line))
		}
		if !more {
			break
		}
	}
	return strings.Join(parts, " < ")
}

type pimpl struct{ n int }

func (p *pimpl) Do(f func() string) string { return f() }

type impl struct{ n int }

func (i impl) Do(f func() string) string { return f() }

func call(f func() string) string { return f() }

func show(label string, f func() string) { fmt.Printf("%s: %s\n", label, f()) }

func main() {
	show("a method value of a pointer receiver", func() string {
		m := (&pimpl{}).Do
		return m(where)
	})
	show("a method value of a value receiver", func() string {
		m := impl{}.Do
		return m(where)
	})
	show("a method expression", func() string {
		m := (*pimpl).Do
		return m(&pimpl{}, where)
	})
	show("the method called directly", func() string {
		p := &pimpl{}
		return p.Do(where)
	})
	show("a closure of one return on its own line", func() string {
		return call(func() string { return call(where) })
	})
	show("the same with a statement before it", func() string {
		x := 1
		_ = x
		return call(func() string { return call(where) })
	})
	show("a closure whose call spans lines", func() string {
		return call(func() string {
			return call(
				where)
		})
	})
}
