package main

import (
	"fmt"
	"strings"
)

var tr []string

func note(s string) { tr = append(tr, s) }

type C struct{ n int }

func (c C) Get() int { return c.n }

func h() int { note("h"); return 3 }

func mk() C { note("mk"); return C{5} }

func use4(v int, fn func() int) { note(fmt.Sprint("use4 ", v, fn())) }

type H struct {
	v  int
	fn func() int
}

func main() {
	use4(h(), mk().Get)
	x := H{h(), mk().Get}
	xs := []any{h(), mk().Get}
	_, _ = x, xs
	func() {
		defer use4(h(), mk().Get)
		note("body")
	}()
	done := make(chan bool)
	go func(v int, fn func() int) { note(fmt.Sprint("go ", v, fn())); close(done) }(h(), mk().Get)
	<-done
	fmt.Println(strings.Join(tr, ","))
}
