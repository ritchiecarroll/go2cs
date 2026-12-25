package main

import (
	"fmt"
	"strings"
)

type fields struct {
	fn  func() int
	add func(int) int
}

type holder struct{ f fields }

func main() {
	fs := fields{fn: func() int { return 7 }, add: func(x int) int { return x + 1 }}
	h := &holder{f: fs}
	a := (fs.fn)()
	b := (fs.add)(2)
	c := (h.f.add)(3)
	d := (strings.ToUpper)("q")
	(fmt.Println)(a, b, c, d)
}
