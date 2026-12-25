package cache

import "P3EH/cache/kinds"

// An embedded interface of a subpackage, its one method overridden.
type holder struct {
	kinds.One
	n int
}

func (c *holder) Get(k string) string { c.n++; return "cached " + c.One.Get(k) }

func New() kinds.One { return &holder{One: kinds.Mem{"a": "1"}} }

type byValue struct{ kinds.One }

func (c byValue) Get(k string) string { return "value " + c.One.Get(k) }

func NewValue() kinds.One { return byValue{kinds.Mem{"a": "2"}} }

func Direct() (string, int) {
	c := &holder{One: kinds.Mem{"a": "1"}}
	var o kinds.One = c
	return c.Get("a") + "/" + o.Get("a"), c.n
}
