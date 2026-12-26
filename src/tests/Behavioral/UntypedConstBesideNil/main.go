package main

import "fmt"

type num interface{ ~int | ~int32 | ~float64 }

const k = 2000000000

func two[T any](v T, p *T) string                          { return fmt.Sprintf("%T %T", v, p) }
func late[T any](p *T, v T) string                         { return fmt.Sprintf("%T %T", p, v) }
func three[S ~[]any, T any](s S, v T, p *T) string         { return fmt.Sprintf("%T %T", v, p) }
func sl[T any](v T, s []T) string                          { return fmt.Sprintf("%T %T", v, s) }
func fn[T any](v T, f func(T)) string                      { return fmt.Sprintf("%T", v) }
func ch[T any](v T, c chan T) string                       { return fmt.Sprintf("%T %T", v, c) }
func nested[T any](v T, m map[string][]T) string           { return fmt.Sprintf("%T", v) }
func pair[K comparable, V any](k K, v V, m map[K]V) string { return fmt.Sprintf("%T %T %T", k, v, m) }
func opt[T any](v T, rest ...*T) string                    { return fmt.Sprintf("%T %d", v, len(rest)) }
func sq[T num](v T, s []T) T                               { return v * v }
func sum[T num](a, b T, m map[int]T) T                     { return a + b }
func say[T num](a T, m map[int]T, done chan bool)          { fmt.Printf("%T %v\n", a, a+a); done <- true }

// p is only read through, or not at all: the converted function takes it by reference.
func keep[T any](v T, p *T) T { return v }

func deref[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

func inGeneric[E num](e E) string {
	return two(e, nil) + " " + two(5, nil) + " " + fmt.Sprint(keep(e, nil))
}

func main() {
	fmt.Println(two(5, nil), two(k, nil), two('r', nil), two(1.5, nil), two("s", nil), two(true, nil))
	fmt.Println(late(nil, 7), late(nil, 'c'), three([]any{}, 5, nil))
	fmt.Println(sl(5, nil), fn(5, nil), ch(5, nil), nested(7, nil))
	fmt.Println(pair(1, 2, nil), pair("a", 2, nil), pair(1, "b", nil))
	fmt.Println(sq(1<<20, nil), sq(3000000, nil), sum(k, k, nil), sum(k+1, 2000000000, nil), sum(-5, 1<<30, nil))
	fmt.Println(sum(1, 2.5, nil), sum(1, int32(2), nil))
	fmt.Println(opt(5, nil), opt(5, nil, nil), opt(5))

	n := 7
	fmt.Println(late(&n, 7), sum(7, n, nil), deref(nil, 5), deref(&n, 5), deref(nil, n), deref(nil, "x"))
	fmt.Println(keep("a", nil), keep(n, nil), keep(5, nil), inGeneric(int32(3)))

	done := make(chan bool)
	go say(k, nil, done)
	<-done
	defer func() { <-done }()
	func() {
		defer say(1<<30, nil, make(chan bool, 1))
	}()
	go say(1.5, nil, done)
}
