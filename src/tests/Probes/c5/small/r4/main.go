package main

import "fmt"

func id[T any](v T) T { return v }

type num interface{ ~int | ~string }
type structPtr[T any] interface{ *T }
type pair struct {
	A [2]int
	N int
}
type hasArr interface{ pair | int }

// one Go type across functions, and a parameter whose constraint is a pointer
func mk1[T any](v T) any                { return id(struct{ V T }{v}) }
func rd1[T num](a any) bool             { id(struct{ V T }{}); _, ok := a.(struct{ V T }); return ok }
func mk2[T any](v T) any                { return id(&struct{ V T }{v}) }
func rd2[T num](a any) bool             { id(&struct{ V T }{}); _, ok := a.(*struct{ V T }); return ok }
func ptr[P structPtr[T], T any](p P) T  { s := id(struct{ Q P }{p}); return *s.Q }
func val[P any](p P) P                  { s := id(struct{ Q P }{p}); return s.Q }
func ptr2[P structPtr[T], T any](p P) T { s := id(&struct{ R P }{p}); return *s.R }
func val2[P any](p P) P                 { s := id(&struct{ R P }{p}); return s.R }
func main() {
	fmt.Println(rd1[int](mk1(1)), rd1[string](mk1(1)), rd2[int](mk2(1)), rd2[string](mk2(1)))
	n := 5
	fmt.Println(ptr(&n), val(6), ptr2(&n), val2("s"))
}
