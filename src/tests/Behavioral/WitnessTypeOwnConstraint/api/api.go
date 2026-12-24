package api

import "fmt"

type Handler interface{ Handle(s string) error }

type Outputter interface{ Output(n int) }

type HandlerOutputter interface {
	Handler
	Outputter
}

type Wide interface {
	Handle(s string) error
	Output(n int)
	Extra() string
}

type Text struct{ N int }

func (t *Text) Handle(s string) error { fmt.Println(s, t.N); return nil }
func (t *Text) Output(n int)          { t.N = n }
func (t *Text) Extra() string         { return "extra" }
