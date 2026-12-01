package main

import "fmt"

type Shape interface{ Area() float64 }

type holder struct{ x any }

// a: the nil arm takes the address of v
func a(x any) string {
	switch v := x.(type) {
	case nil:
		p := &v
		*p = 7
		return fmt.Sprint("a nil ", v)
	case int:
		return fmt.Sprint("a int ", v)
	}
	return "a other"
}

// b: the nil arm's closure reads and writes v
func b(x any) string {
	switch v := x.(type) {
	case nil:
		set := func() { v = "set" }
		set()
		return fmt.Sprint("b nil ", v)
	case string:
		return "b string " + v
	}
	return "b other"
}

// c: an int arm takes the address of v, the nil arm reads it
func c(x any) string {
	switch v := x.(type) {
	case int:
		p := &v
		*p++
		return fmt.Sprint("c int ", v)
	case nil:
		return fmt.Sprint("c nil ", v == nil)
	}
	return "c other"
}

// d: two switches in one function, both nil arms read
func d(x, y any) string {
	s := ""
	switch v := x.(type) {
	case nil:
		s += fmt.Sprint("d1 nil ", v, " ")
	}
	switch v := y.(type) {
	case nil:
		s += fmt.Sprint("d2 nil ", v)
	default:
		s += fmt.Sprint("d2 other ", v)
	}
	return s
}

// e: the guard is a field, and a nested switch
func e(h holder, y any) string {
	switch v := h.x.(type) {
	case nil:
		switch w := y.(type) {
		case nil:
			return fmt.Sprint("e nil nil ", v, w)
		default:
			return fmt.Sprint("e nil other ", v, w)
		}
	}
	return "e other"
}

// f: parenthesized nil, and the arm is last after default
func f(x any) string {
	switch v := x.(type) {
	default:
		return fmt.Sprint("f other ", v)
	case (nil):
		return fmt.Sprint("f nil ", v)
	}
}

// g: a deferred closure in the nil arm reads v
func g(x any) (s string) {
	switch v := x.(type) {
	case nil:
		defer func() { s = fmt.Sprint("g nil ", v) }()
		v = 3
	}
	return "g other"
}

// h: a non-empty interface guard passed on at its type
func area(s Shape) string {
	if s == nil {
		return "no shape"
	}
	return "shape"
}

func h(s Shape) string {
	switch v := s.(type) {
	case nil:
		return area(v)
	}
	return "h other"
}

// i: generic function, guard is any(t)
func i[T any](t T) string {
	switch v := any(t).(type) {
	case nil:
		return fmt.Sprint("i nil ", v)
	case int:
		return fmt.Sprint("i int ", v)
	}
	return "i other"
}

// j: a receive as the guard
func j(ch chan any) string {
	switch v := (<-ch).(type) {
	case nil:
		return fmt.Sprint("j nil ", v, " left ", len(ch))
	}
	return "j other"
}

func main() {
	fmt.Println(a(nil), a(1), a("s"))
	fmt.Println(b(nil), b("q"))
	fmt.Println(c(nil), c(4))
	fmt.Println(d(nil, nil), d(1, 2))
	fmt.Println(e(holder{}, nil), e(holder{}, 5), e(holder{1}, nil))
	fmt.Println(f(nil), f(2))
	fmt.Println(g(nil), g(1))
	fmt.Println(h(nil))
	var e2 error
	fmt.Println(i(e2), i(3), i("x"))
	ch := make(chan any, 2)
	ch <- nil
	ch <- 1
	fmt.Println(j(ch))
}
