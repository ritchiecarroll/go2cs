package main

import (
	"context"
	"errors"
	"fmt"
)

type Stop func(error)

func pairS() (context.Context, context.CancelCauseFunc) {
	return context.WithCancelCause(context.Background())
}

func use(ctx context.Context, cancel func(error)) {
	cancel(errors.New("spread"))
	fmt.Println(ctx.Err(), context.Cause(ctx))
}

func useNamed(n int, s Stop) {
	fmt.Println("named", n, s == nil)
}

func useMany(label string, fs ...func(error)) {
	fmt.Println(label, len(fs), fs[0] == nil, fs[1] != nil)
}

func two() (int, func(error)) { return 4, func(error) {} }

func twoNil() (int, func(error)) { return 5, nil }

func labeled() (string, Stop, Stop) { return "many", nil, func(error) {} }

func pair() (context.CancelCauseFunc, context.CancelCauseFunc) {
	_, c1 := context.WithCancelCause(context.Background())
	_, c2 := context.WithCancelCause(context.Background())
	return c1, c2
}

func three() (int, func(error), string) { return 3, func(error) {}, "x" }

var ga, gb func(error) = pair()

func main() {
	// A multi-value call spread as the arguments of a call whose func-typed parameter differs from the result.
	use(context.WithCancelCause(context.Background()))
	use(pairS())
	useNamed(two())
	useNamed(twoNil())
	useMany(labeled())
	// A func literal called at once, with a multi-value call as its arguments.
	func(n int, s Stop) { fmt.Println("literal", n, s == nil) }(two())

	// A multi-variable declaration or assignment from a multi-value call.
	var a, b func(error) = pair()
	fmt.Println(a != nil, b != nil, ga != nil, gb != nil)
	var m, st, u = 0, Stop(nil), ""
	m, st, u = three()
	fmt.Println(m, st != nil, u)
}
