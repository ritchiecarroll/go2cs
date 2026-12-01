package main

import "fmt"

type List []int

func (l *List) Push(x int) { *l = append(*l, x) }

type Fn func() int

func grow(l *List)                { *l = append(*l, 9) }
func isNil(f *Fn) bool            { return *f == nil }
func count(m *map[string]int) int { return len(*m) }

// a: the address feeds a ref-lowered call and nothing else (the row's shape)
func onlyRef(x any) string {
	switch v := x.(type) {
	case List:
		grow(&v)
		return fmt.Sprint(v)
	case Fn:
		return fmt.Sprint(isNil(&v))
	case map[string]int:
		return fmt.Sprint(count(&v))
	}
	return "?"
}

// b: a ref-lowered call beside a pointer-method call, a method value, a deferred call
func refAndMethod(x any) string {
	switch v := x.(type) {
	case List:
		grow(&v)
		v.Push(1)
		return fmt.Sprint(v)
	}
	return "?"
}

func refAndMethodValue(x any) string {
	switch v := x.(type) {
	case List:
		grow(&v)
		f := v.Push
		f(2)
		return fmt.Sprint(v)
	}
	return "?"
}

func refAndDefer(x any) (s string) {
	switch v := x.(type) {
	case List:
		defer func() { s = fmt.Sprint(v) }()
		grow(&v)
		defer v.Push(3)
	}
	return "?"
}

// c: a ref-lowered call beside a closure that writes the binding, and beside a stored address
func refAndClosure(x any) string {
	switch v := x.(type) {
	case List:
		grow(&v)
		add := func() { v = append(v, 4) }
		add()
		return fmt.Sprint(v)
	}
	return "?"
}

func refAndStore(x any) string {
	switch v := x.(type) {
	case List:
		grow(&v)
		p := &v
		*p = append(*p, 5)
		return fmt.Sprint(v)
	}
	return "?"
}

func main() {
	fmt.Println(onlyRef(List{1}), onlyRef(Fn(nil)), onlyRef(map[string]int{"a": 1}))
	fmt.Println(refAndMethod(List{1}), refAndMethodValue(List{1}), refAndDefer(List{1}))
	fmt.Println(refAndClosure(List{1}), refAndStore(List{1}))
}
