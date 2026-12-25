// A tuple assignment whose first destination is a pointer dereference and whose later destination panics: Go has
// already stored the first value when the panic comes.
package main

import "fmt"

func f1() (out string) {
	p := new(int)
	*p = 1
	a := []int{10, 20, 30}
	i := 9
	defer func() {
		r := recover()
		out = fmt.Sprint(r, " | ", *p)
	}()
	(*p), a[i] = 5, 1
	return
}

func f2() (out string) {
	p := new(int)
	*p = 1
	a := []int{10, 20, 30}
	i := 9
	defer func() {
		r := recover()
		out = fmt.Sprint(r, " | ", *p)
	}()
	*p, a[i] = 5, 1
	return
}

func f3(p *int) (out string) {
	a := []int{10, 20, 30}
	i := 9
	defer func() {
		r := recover()
		out = fmt.Sprint(r, " | ", *p)
	}()
	(*p), a[i] = 5, 1
	return
}

func f4() (out string) {
	p := new(int)
	*p = 1
	var q *int
	defer func() {
		r := recover()
		out = fmt.Sprint(r, " | ", *p)
	}()
	(*p), *q = 5, 1
	return
}

func main() {
	fmt.Println("01 parenthesized, local pointer |", f1())
	fmt.Println("02 bare, local pointer |", f2())
	one := 1
	fmt.Println("03 parenthesized, parameter |", f3(&one))
	fmt.Println("04 parenthesized, nil pointer second |", f4())
}
