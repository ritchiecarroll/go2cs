package main

import (
	"fmt"
	"math/rand"
	"strings"
	"unicode/utf8"
)

// Types that embed under a name the namespace also has, each with a method named like something of this package, which
// gives it a holder. The holder names the type through its class, and the methods the type declares outrank the promoted
// ones, called on the type or through an interface.

type store interface {
	Get(k string) string
	Put(k, v string) int
	Limit() string
}

type memory map[string]string

func (m memory) Get(k string) string { return m[k] }
func (m memory) Put(k, v string) int { m[k] = v; return len(m) }
func (m memory) Limit() string       { return "memory" }

// An embedded interface, overridden by value and by pointer receivers.
type unicode struct {
	store
	puts int
}

func (u *unicode) Put(k, v string) int { u.puts++; return u.store.Put(k, "["+v+"]") * 100 }
func (u unicode) Limit() string        { return "unicode over " + u.store.Limit() }

// An embedded struct of another package, two of whose methods it overrides.
type container struct {
	strings.Builder
	n int
}

func (c *container) Limit() int                        { return Limit }
func (c *container) Len() int                          { return -c.Builder.Len() }
func (c *container) WriteString(s string) (int, error) { c.n++; return c.Builder.WriteString(s + ";") }

// An embedded struct of this package, below another.
type encoding struct{ *unicode }

func (e encoding) Get(k string) string { return "<" + e.unicode.Get(k) + ">" }
func (e encoding) Scale() int          { return Scale(e.puts) }

// A promoted method that names the type itself, and a type defined over a struct that promotes.
type chain interface {
	Next(u *unicode) *unicode
	Copy(u unicode) unicode
}

type step struct{}

func (step) Next(u *unicode) *unicode { u.puts += 10; return u }
func (step) Copy(u unicode) unicode   { u.puts += 100; return u }

type text struct {
	chain
	tag string
}

func (t text) Limit() int { return Limit + len(t.tag) }

type sync encoding

func (s sync) Scale() int { return -Scale(s.puts) }

func lengths(s interface {
	Len() int
	WriteString(string) (int, error)
	String() string
}) string {
	n, _ := s.WriteString("ab")
	return fmt.Sprint(n, " ", s.Len(), " ", s.String())
}

func embeds() {
	u := &unicode{store: memory{}}
	var s store = u
	fmt.Println(s.Put("a", "1"), s.Get("a"), s.Limit(), u.puts)
	s = &unicode{store: u}
	fmt.Println(s.Limit(), u.Limit())

	c := &container{}
	fmt.Println(lengths(c), c.Len(), c.n, c.Cap() > 0)

	s = encoding{u}
	fmt.Println(s.Get("a"), s.Put("b", "2"), s.Limit(), u.puts)

	t := text{step{}, "t"}
	next, cp := t.Next(u), chain(t).Copy(*u)
	fmt.Println(next == u, u.puts, cp.puts, t.Limit(), encoding{u}.Scale(), c.Limit())

	h := sync{u}
	s = h
	fmt.Println(h.Get("a"), s.Put("c", "3"), s.Limit(), u.puts, h.Scale())
	fmt.Println(rand.New(rand.NewSource(1)).Intn(1), utf8.RuneLen('é'))
}
