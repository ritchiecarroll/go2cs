package main

import (
	"fmt"

	"example.com/zeroembed/opt"
)

type option interface{ Apply(*opt.Settings) }

type withReadAPI struct {
	opt.EmbeddableAdapter
	useJSON bool
}

func with() option { return &withReadAPI{useJSON: true} }

func main() {
	var s opt.Settings
	w := with()
	w.Apply(&s)
	fmt.Println(s.N, w.(*withReadAPI).useJSON)
}
