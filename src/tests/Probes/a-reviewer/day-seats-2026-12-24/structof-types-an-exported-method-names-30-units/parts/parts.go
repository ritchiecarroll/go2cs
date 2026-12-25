// Package parts has the interfaces and the embedded types the other packages build on.
package parts

import "fmt"

type Store interface {
	Get(k string) string
	Put(k, v string)
	Name() string
}

type Getter interface{ Get(k string) string }

type Mem struct {
	m map[string]string
	N string
}

func NewMem(n string) *Mem         { return &Mem{map[string]string{}, n} }
func (m *Mem) Get(k string) string { return "mem:" + m.m[k] }
func (m *Mem) Put(k, v string)     { m.m[k] = v }
func (m *Mem) Name() string        { return "mem " + m.N }

type Base struct {
	Tag   string
	Count int
}

func (b Base) Get(k string) string { return "base(" + b.Tag + ")." + k }
func (b *Base) Put(k, v string)    { b.Count++; b.Tag += "+" + k + v }
func (b Base) Name() string        { return fmt.Sprint("base ", b.Tag, " ", b.Count) }

type GBase[T any] struct{ V T }

func (g GBase[T]) Get() T       { return g.V }
func (g *GBase[T]) Set(v T)     { g.V = v }
func (g GBase[T]) Name() string { return fmt.Sprintf("gbase %v", g.V) }

type Holder[T any] interface {
	Get() T
	Name() string
}

type Setter[T any] interface {
	Holder[T]
	Set(v T)
}

func Describe(s Store) string { s.Put("d", "v"); return s.Name() + "/" + s.Get("d") }

func Ask(g Getter) string { return "ask " + g.Get("q") }

func Held[T any](h Holder[T]) string { return fmt.Sprint(h.Name(), "=", h.Get()) }
