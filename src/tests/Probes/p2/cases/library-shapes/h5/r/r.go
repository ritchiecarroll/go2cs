package r

import "fmt"

type Cmd struct{ N int }

func (c *Cmd) Result() (int, error) { return c.N, nil }

type HashCmdable interface {
	HSet(key string, values ...any) *Cmd
}

type Cmdable interface {
	HashCmdable
	Ping() string
}

type Client interface {
	Cmdable
	Close() error
}

type cmdable func(s string) error

func (c cmdable) HSet(key string, values ...any) *Cmd {
	fmt.Printf("%s %T %v\n", key, values[0], values[0])
	return &Cmd{len(values)}
}

func (c cmdable) Ping() string { return "ping" }

type Real struct{ cmdable }

func (r *Real) Close() error { return nil }

func New() Client { return &Real{func(string) error { return nil }} }
