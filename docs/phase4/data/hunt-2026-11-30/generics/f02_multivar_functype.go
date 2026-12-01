package main

import (
	"context"
	"fmt"
)

type Stop func(error)

func pair() (context.CancelCauseFunc, context.CancelCauseFunc) {
	_, c1 := context.WithCancelCause(context.Background())
	_, c2 := context.WithCancelCause(context.Background())
	return c1, c2
}

func three() (int, func(error), string) { return 3, func(error) {}, "x" }

var ga, gb func(error) = pair()

func main() {
	var a, b func(error) = pair()
	fmt.Println(a != nil, b != nil, ga != nil, gb != nil)
	var n, s, t = three()
	var m, st, u2 = 0, Stop(nil), ""
	m, st, u2 = three()
	fmt.Println(n, s != nil, t, m, st != nil, u2)
}
