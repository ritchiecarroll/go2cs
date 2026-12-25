package store

import "example.com/p6/store/kinds"

// store overrides two methods of the store it wraps.
type store struct {
	kinds.Store
	puts int
}

func (s *store) Put(k, v string) int { s.puts++; return s.Store.Put(k, "["+v+"]") * 100 }
func (s *store) Name() string        { return "wrapped " + s.Store.Name() }

func New() (kinds.Store, func() int) {
	s := &store{Store: &kinds.Mem{M: map[string]string{}}}
	return s, func() int { return s.puts }
}

type inner struct{ kinds.Store }

// Store in its own names: a parameter and a result of the hidden type, promoted through an interface.
type chain interface {
	Next(s *store) *store
	Plain(s store) store
}

type one struct{}

func (one) Next(s *store) *store { s.puts += 10; return s }
func (one) Plain(s store) store  { s.puts += 100; return s }

type linked struct {
	chain
	tag string
}

// defined is store under another name; over is defined over a struct that promotes.
type defined store

type base struct{ inner }

type over base

func All() []any {
	s := &store{Store: &kinds.Mem{M: map[string]string{}}}
	var c chain = linked{one{}, "t"}
	p := c.Next(s)
	q := linked{one{}, "u"}.Plain(*p)
	d := defined(*s)
	o := over{inner{s}}
	var k kinds.Store = &o
	return []any{p == s, s.puts, q.puts, d.Get("a"), d.Name(), k.Put("z", "1"), o.Name(), o.Get("z"), s.puts}
}
