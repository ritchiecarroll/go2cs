package main

import (
	"fmt"

	"example.com/v1/opt"
)

type readAPI struct {
	opt.Adapter
	json bool
}

func (w *readAPI) ApplyStorage(b *bool) { *b = w.json }

func WithJSON() opt.Option { return &readAPI{json: true} }

func main() {
	fmt.Println(opt.Run(WithJSON()))
	r := readAPI{json: true}
	var b bool
	r.ApplyStorage(&b)
	r.Apply(nil)
	fmt.Println(b, r)
}
