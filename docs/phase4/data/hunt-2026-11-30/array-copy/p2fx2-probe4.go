package main

import (
	"bytes"
	"fmt"
	"os"
	"time"
)

var g [2]int

type K int

func (k K) String() string { g[0] = 7; return "k" }

type Emb struct{ *K }

type F func()

func (f F) String() string { g[0] = 7; return "f" }

type Wr struct{ n int }

func (w *Wr) Write(p []byte) (int, error) { g[0] = 7; return os.Stdout.Write(p) }
func (w *Wr) String() string             { return "wr" }

type plain struct {
	a [2]int
	s string
	p *int
}

type inner struct{ k K }
type outer struct{ in inner }
type ptrHolder struct{ k *K }

func main() {
	a := [2]int{1, 2}
	n := 3
	pl := plain{a: a}
	// near misses: no operand offers a method, the exemption holds
	fmt.Println("plain", a, n, pl, len(a))
	fmt.Printf("%d %v %s\n", n, a, "s")
	var buf bytes.Buffer
	fmt.Fprintln(&buf, a)
	fmt.Fprintf(os.Stdout, "%v %v\n", a, pl.a)
	w := &Wr{}
	fmt.Fprintln(w, g)
	g[0] = 0
	m := map[string]int{"x": 1}
	fmt.Println(m, a, []int{1}, &n == nil)
	// refused: some operand offers a method
	k := K(1)
	fmt.Println(k, g)
	g[0] = 0
	fmt.Println(&k, g)
	g[0] = 0
	fmt.Println(map[K]int{k: 1}, g)
	g[0] = 0
	fmt.Println([]K{k}, g)
	g[0] = 0
	fmt.Println(outer{}, g)
	g[0] = 0
	fmt.Println(Emb{&k}, g)
	g[0] = 0
	fmt.Println(ptrHolder{&k}, g)
	g[0] = 0
	fmt.Println(F(func() {}), g)
	g[0] = 0
	fmt.Println(time.Second, g)
	fmt.Println(g, k)
	g[0] = 0
	fmt.Fprintln(os.Stdout, k, g)
	g[0] = 0
	e := fmt.Errorf("%v %v", g, k)
	fmt.Println(e)
	g[0] = 0
	s := fmt.Sprintln(g, struct{ k K }{k})
	fmt.Print(s)
}
