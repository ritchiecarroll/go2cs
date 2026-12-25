package main

import "fmt"

type S struct{ n int }

func noClosure(v *S) {
	p := &v
	*p = &S{n: 30}
	fmt.Println("noClosure", v.n)
}

func readOnlyClosure(v *S) {
	f := func() int { return v.n }
	p := &v
	*p = &S{n: 40}
	fmt.Println("readOnlyClosure", v.n, f())
}

func closureTakes(v *S) {
	f := func() { p := &v; *p = &S{n: 50} }
	f()
	fmt.Println("closureTakes", v.n)
}

func (v *S) recv() {
	f := func() { p := &v; *p = &S{n: 60} }
	f()
	fmt.Println("recv", v.n)
}

func main() {
	noClosure(&S{n: 1})
	readOnlyClosure(&S{n: 1})
	closureTakes(&S{n: 1})
	(&S{n: 1}).recv()
}
