package main

import "fmt"

type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

func toAnyT[T any](ch chan T) any {
	var x any
	select {
	case x = <-ch:
	}
	return x
}

func toErrT[T any](ch chan T) error {
	var x any
	select {
	case x = <-ch:
	}
	e, _ := x.(error)
	return e
}

func plainT[T any](v T) any {
	var x any
	x = v
	return x
}

func main() {
	cp := make(chan *myErr, 1)
	cp <- nil
	x := toAnyT(cp)
	fmt.Printf("%v %T\n", x == nil, x)
	cp <- &myErr{"e"}
	fmt.Println(toErrT(cp))
	cm := make(chan map[string]int, 1)
	cm <- nil
	y := toAnyT(cm)
	fmt.Printf("%v %T\n", y == nil, y)
	cf := make(chan func(), 1)
	cf <- nil
	z := toAnyT(cf)
	fmt.Printf("%v %T\n", z == nil, z)
	ci := make(chan int, 1)
	ci <- 3
	fmt.Println(toAnyT(ci))
	var np *myErr
	w := plainT(np)
	fmt.Printf("%v %T\n", w == nil, w)
}
