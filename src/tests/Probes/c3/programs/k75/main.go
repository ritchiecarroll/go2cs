package main

import "fmt"

func a() {
	defer func() { fmt.Println("outer a", recover()) }()
	defer func() {
		defer recover()
	}()
	panic("a")
}
func b() {
	defer func() { fmt.Println("outer b", recover()) }()
	defer recover()
	panic("b")
}
func c() (r int) {
	defer func() { fmt.Println("outer c", recover()) }()
	defer func() {
		defer recover()
		panic("c2")
	}()
	panic("c1")
}
func d() {
	defer func() { fmt.Println("outer d", recover()) }()
	defer func() {
		defer func() { fmt.Println("mid d", recover()) }()
	}()
	panic("d")
}
func helper() { defer recover() }
func e() {
	defer func() { fmt.Println("outer e", recover()) }()
	defer helper()
	panic("e")
}
func g() {
	defer func() { fmt.Println("outer g", recover()) }()
	defer func() { helper() }()
	panic("g")
}
func h() {
	defer func() { fmt.Println("outer h", recover()) }()
	defer func() {
		defer recover()
		defer recover()
		fmt.Println("in h")
	}()
	panic("h")
}
func i() {
	defer func() { fmt.Println("outer i", recover()) }()
	defer func() {
		defer fmt.Println("i", recover())
	}()
	panic("i")
}

func main() {
	for _, f := range []func(){a, b, func() { c() }, d, e, g, h, i} {
		func() {
			defer func() { fmt.Println("top", recover()) }()
			f()
		}()
	}
}
