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

func useNamed(n int, s Stop) { s(nil); fmt.Println("named", n) }

func two() (int, func(error)) { return 4, func(error) {} }

func main() {
	use(context.WithCancelCause(context.Background()))
	use(pairS())
	useNamed(two())
}
