package main

import "fmt"

type cfg struct{ n int }
type Option func(*cfg)

func With(n int) Option { return func(c *cfg) { c.n = n } }
func New(opts ...Option) *cfg {
	c := &cfg{}
	for _, o := range opts {
		o(c)
	}
	return c
}
func main() { fmt.Println(New(With(3)).n, New().n) }
