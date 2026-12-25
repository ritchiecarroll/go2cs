package main

import "fmt"

type S struct{ n int }

func local() {
	v := &S{n: 1}
	f := func() { p := &v; *p = &S{n: 50} }
	f()
	fmt.Println("local", v.n)
}

func main() { local() }
