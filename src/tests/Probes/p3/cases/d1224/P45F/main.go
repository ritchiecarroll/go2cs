package main

import "fmt"

type pt struct{ A, B int }

type lener int

func (l lener) Len() int { return int(l) }

// Each pair is a maker and an asker in two functions.
func mkNamed[T any](v T) any {
	return &struct {
		P pt
		E error
		A any
		Z struct{}
		X T
	}{X: v}
}
func askNamed[E any](a any) bool {
	_, ok := a.(*struct {
		P pt
		E error
		A any
		Z struct{}
		X E
	})
	return ok
}

func mkIface[T any](v T) any {
	return &struct {
		R interface{ Len() int }
		X T
	}{lener(2), v}
}
func askIface[E any](a any) (int, bool) {
	p, ok := a.(*struct {
		R interface{ Len() int }
		X E
	})
	if !ok {
		return -1, false
	}
	return p.R.Len(), true
}

func mkFunc[T any](v T) any {
	return &struct {
		F func(struct{ Y T }) T
		X T
	}{X: v}
}
func askFunc[E any](a any) bool {
	_, ok := a.(*struct {
		F func(struct{ Y E }) E
		X E
	})
	return ok
}

func mkSlice[T any](v T) any { return &struct{ S []struct{ Y T } }{[]struct{ Y T }{{v}}} }
func askSlice[E any](a any) (int, bool) {
	p, ok := a.(*struct{ S []struct{ Y E } })
	if !ok {
		return -1, false
	}
	return len(p.S), true
}

func mkEmptyIn[T any](v T) any { return &struct {
	In struct{}
	X  T
}{struct{}{}, v} }
func askEmptyIn[E any](a any) bool {
	_, ok := a.(*struct {
		In struct{}
		X  E
	})
	return ok
}

func mkAnyIn[T any](v T) any { return &struct {
	In interface{}
	X  T
}{v, v} }
func askAnyIn[E any](a any) bool {
	_, ok := a.(*struct {
		In interface{}
		X  E
	})
	return ok
}

func main() {
	fmt.Println(1, askNamed[int](mkNamed(1)), askNamed[string](mkNamed(1)))
	l, ok1 := askIface[int](mkIface(1))
	_, ok1b := askIface[string](mkIface(1))
	fmt.Println(2, l, ok1, ok1b)
	fmt.Println(3, askFunc[int](mkFunc(1)), askFunc[string](mkFunc(1)))
	n, ok := askSlice[int](mkSlice(1))
	_, ok2 := askSlice[string](mkSlice(1))
	fmt.Println(4, n, ok, ok2)
	fmt.Println(5, askEmptyIn[int](mkEmptyIn(1)), askEmptyIn[string](mkEmptyIn(1)), askAnyIn[int](mkAnyIn(1)), askAnyIn[string](mkAnyIn(1)))
}
