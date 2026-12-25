package main

import "fmt"

func f(p, q *any) any {
	p, ok := q, true
	_ = ok
	return *p
}

func work(p, q *int) int {
	var ok bool
	p, ok = q, true
	_ = ok
	return *p
}

func one(p *int, next func() (*int, error)) int {
	p, err := next()
	_ = err
	return *p
}

func main() {
	var a, b any = 1, 2
	fmt.Println(f(&a, &b) == any(2), a, b)
	x, y := 3, 4
	fmt.Println(work(&x, &y), x, y, one(&x, func() (*int, error) { return &y, nil }), x)
}
