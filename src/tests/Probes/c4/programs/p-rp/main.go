package main

import "fmt"

func f() (bad bool) {
	defer func() { recover() }()
	var p *int
	bad, _ = true, *p
	return
}

func g() (bool, int) {
	defer func() { recover() }()
	var p *int
	return true, *p
}

func h() (_ bool, _ int) {
	defer func() { recover() }()
	var p *int
	return true, *p
}

func i() (a bool, b int) {
	defer func() { recover() }()
	var p *int
	return true, *p
}

func j(s []int) (a int, b string, c int) {
	defer func() { recover() }()
	return 1, "x", s[5]
}

func main() {
	fmt.Println(f())
	fmt.Println(g())
	fmt.Println(h())
	fmt.Println(i())
	fmt.Println(j(nil))
}
