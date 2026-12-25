package main

import (
	"fmt"
	"io"
	"strings"
)

type T struct{ n int }

func (t *T) S(i int) { t.n = i }
func (t *T) V() int  { return t.n }

type Wide interface {
	S(int)
	V() int
}

type Narrow interface{ V() int }

type One struct{ i Narrow }
type Two struct {
	name string
	i    Narrow
}
type Rd struct{ r io.Reader }
type Emb struct{ Narrow }

func f() Wide { return &T{7} }

func ret() Narrow { return f() }

func take(n Narrow) int { return n.V() }

func main() {
	w := f()
	fmt.Println(One{f()}.i.V())
	fmt.Println((&One{f()}).i.V())
	fmt.Println(One{i: f()}.i.V(), One{w}.i.V())
	fmt.Println(Two{"a", f()}.i.V(), Two{i: w}.i.V())
	fmt.Println(Emb{f()}.V(), Emb{Narrow: w}.V())
	var n Narrow = f()
	n = w
	fmt.Println(n.V(), ret().V(), take(f()))
	ns := []Narrow{f(), w}
	nm := map[string]Narrow{"x": f()}
	na := [1]Narrow{w}
	fmt.Println(ns[1].V(), nm["x"].V(), na[0].V())
	var rs io.ReadSeeker = strings.NewReader("hi")
	b, _ := io.ReadAll(Rd{rs}.r)
	fmt.Println(string(b))
	var rc io.ReadCloser = io.NopCloser(strings.NewReader("yo"))
	b, _ = io.ReadAll((&Rd{rc}).r)
	fmt.Println(string(b))
	os := []One{{f()}, {w}}
	fmt.Println(os[1].i.V())
}
