package main

import (
	"context"
	"fmt"
	"time"
)

type app struct {
	context.Context
	name string
}

type request struct {
	*app
	context.Context
	errors int
}

func (r *request) Value(key any) any {
	if key == "errors" {
		return r.errors
	}
	return r.Context.Value(key)
}

type handler struct {
	*request
	digest string
}

func show(ctx context.Context) {
	d, ok := ctx.Deadline()
	fmt.Println(d.IsZero(), ok, ctx.Done() == nil, ctx.Err(), ctx.Value("errors"), ctx.Value("name"))
}

func main() {
	base, cancel := context.WithDeadline(context.WithValue(context.Background(), "name", "base"), time.Date(2126, 1, 1, 0, 0, 0, 0, time.UTC))
	defer cancel()
	a := &app{context.WithValue(context.Background(), "name", "app"), "a"}
	r := &request{a, base, 3}
	h := &handler{r, "sha"}
	show(a)
	show(r)
	show(h)
	fmt.Println(h.name, h.errors, h.digest)
}
