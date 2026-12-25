package main

import "fmt"

// order of what an assignment stores and what its right side evaluates
func f() (done bool) {
	defer func() { recover() }()
	var p *int
	done, _ = true, *p
	return
}

func g() (n int, err error) {
	defer func() { recover() }()
	var m map[string][]int
	n, _ = 5, m["x"][3]
	return
}

type box struct{ v *int }

func (b *box) set() (ok bool) {
	defer func() { recover() }()
	ok, _ = true, b.v
	ok, _ = false, *b.v
	return
}

func k() (s string) {
	defer func() { recover() }()
	var i any = 3
	s, _ = "set", i.(string)
	return
}

func l() (s string, t int) {
	defer func() { recover() }()
	var p *int
	s, t = "set", *p
	return
}

func m() (s string) {
	defer func() { recover() }()
	z := 0
	_, s = 1/z, "set"
	return
}

func c() (s string, r int) {
	defer func() { recover() }()
	h := func() int { return len(s) }
	s, _ = "set", h()
	r = h()
	var u int
	s, u = "again", h()
	r = u
	return
}

func main() {
	fmt.Println(f())
	fmt.Println(g())
	fmt.Println((&box{}).set())
	fmt.Println(k())
	fmt.Println(l())
	fmt.Println(m())
	fmt.Println(c())
	s := "abc"
	t := 0
	size := func() int { return len(s) }
	s, _ = "longer", func() int { t = size(); return t }()
	fmt.Println(s, t)
}
