package main

import (
	"fmt"

	"example.com/jd/opt"
	"example.com/jd/opt/inner"
)

type config struct {
	useJSON bool
	bufs    []int
}

type storageOption interface {
	opt.ClientOption
	ApplyOpt(*config)
}

type withReadAPI struct {
	inner.EmbeddableAdapter
	useJSON bool
}

func WithJSONReads() opt.ClientOption { return &withReadAPI{useJSON: true} }

func (w *withReadAPI) ApplyOpt(c *config) { c.useJSON = w.useJSON }

type withMeter struct {
	inner.EmbeddableAdapter
	bufs []int
}

func WithMeter(b ...int) opt.ClientOption { return &withMeter{bufs: b} }

func (w *withMeter) ApplyOpt(c *config) { c.bufs = w.bufs }

func newConfig(opts ...opt.ClientOption) config {
	var c config
	for _, o := range opts {
		o.Apply(&inner.DialSettings{})
		if s, ok := o.(storageOption); ok {
			s.ApplyOpt(&c)
		}
	}
	return c
}

func main() { fmt.Printf("%+v\n", newConfig(WithJSONReads(), WithMeter(1, 2))) }
