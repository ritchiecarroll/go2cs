package main

import "fmt"

type Result[T any] struct {
	Val T
	Err error
}

type Source[T any] interface{ Next() Result[T] }

type counter struct{ n int }

func (c *counter) Next() Result[int] { c.n++; return Result[int]{Val: c.n} }

type words struct{ ws []string }

func (w *words) Next() Result[string] {
	if len(w.ws) == 0 {
		return Result[string]{Err: fmt.Errorf("done")}
	}
	v := w.ws[0]
	w.ws = w.ws[1:]
	return Result[string]{Val: v}
}

func Drain[T any](s Source[T], max int) []T {
	var r []T
	for i := 0; i < max; i++ {
		res := s.Next()
		if res.Err != nil {
			break
		}
		r = append(r, res.Val)
	}
	return r
}

func main() {
	fmt.Println(Drain[int](&counter{}, 3))
	fmt.Println(Drain[string](&words{[]string{"a", "b"}}, 5))
	var s Source[int] = &counter{10}
	fmt.Printf("%+v\n", s.Next())
}
