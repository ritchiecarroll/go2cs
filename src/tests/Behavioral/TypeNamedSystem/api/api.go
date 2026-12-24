// Package api declares a struct named System, as github.com/hashicorp/nomad/api does.
package api

import (
	"fmt"
	"sync"
)

type System struct {
	Name  string
	count int
}

func (s *System) GC() string    { s.count++; return fmt.Sprint("gc ", s.Name, s.count) }
func (s System) String() string { return "system " + s.Name }

type Client struct {
	n      int
	mu     sync.Mutex
	system System
	hooks  map[string]func(int) int
	ch     chan func() string
}

func NewClient(n int) *Client {
	return &Client{n: n, system: System{Name: "s"}, hooks: map[string]func(int) int{}, ch: make(chan func() string, 1)}
}

func (c *Client) System() *System { return &c.system }

func (c *Client) Watch(f func(int) error, opts ...func(int)) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()

	for _, o := range opts {
		o(c.n)
	}

	return f(c.n)
}

func (c *Client) Hook(name string, f func(int) int) func() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hooks[name] = f

	return func() int { return c.hooks[name](c.n) }
}

func (c *Client) Later(f func() string) <-chan func() string {
	go func() { c.ch <- f }()

	return c.ch
}

func (s System) Each(f func(string) bool) func() { return func() { f(s.Name) } }

type Derived System

type Embeds struct {
	*System
	Extra func() (int, error)
}

type Op func(System) System

func (o Op) Apply(s System) System { return o(s) }

type Grid [2]System
type List []System
type Table map[string]System

type Runner interface {
	Run(func(int) int, ...func()) func() string
}

type runner struct{ System }

func (r runner) Run(f func(int) int, g ...func()) func() string {
	for _, each := range g {
		each()
	}

	return func() string { return fmt.Sprint(r.Name, f(2)) }
}

func NewRunner(name string) Runner { return runner{System{Name: name}} }
