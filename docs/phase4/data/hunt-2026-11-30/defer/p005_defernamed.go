package main

import (
	"errors"
	"fmt"
)

func double() (n int) {
	defer func() { n *= 2 }()
	n = 3
	return n + 1
}

func overwrite() (s string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
			s = "fallback"
		}
	}()
	s = "before"
	panic("boom")
}

func noPanic() (x int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("unexpected")
		}
	}()
	return 7, nil
}

func order() (out []int) {
	for i := 0; i < 3; i++ {
		defer func() { out = append(out, i) }()
	}
	return []int{100}
}

func nakedReturnChange() (a, b int) {
	defer func() { a, b = b, a }()
	a, b = 1, 2
	return
}

func returnExprNotNamed() int {
	x := 1
	defer func() { x = 99 }()
	return x
}

func ptrResult() (p *int) {
	v := 5
	p = &v
	defer func() { *p = 6 }()
	return p
}

func main() {
	fmt.Println(double())
	fmt.Println(overwrite())
	fmt.Println(noPanic())
	fmt.Println(order())
	fmt.Println(nakedReturnChange())
	fmt.Println(returnExprNotNamed())
	fmt.Println(*ptrResult())
}
