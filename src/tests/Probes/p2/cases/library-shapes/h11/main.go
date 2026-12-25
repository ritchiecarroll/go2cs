package main

import (
	"context"
	"fmt"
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
	if key == "name" {
		return r.name
	}

	return r.Context.Value(key)
}

type handler struct {
	*request
	digest string
}

func show(ctx context.Context) {
	fmt.Println(ctx.Err(), ctx.Value("name"), ctx.Value("other"))
}

func main() {
	a := &app{context.Background(), "registry"}
	r := &request{app: a, Context: context.WithValue(context.Background(), "other", 3)}
	h := handler{r, "sha"}
	show(a)
	show(r)
	show(h)
	show(&h)
}
