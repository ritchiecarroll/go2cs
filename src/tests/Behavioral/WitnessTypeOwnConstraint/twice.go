package main

import "fmt"

// A constraint can have one method from two interfaces that each declare it, `Close` here, as Go allows since 1.14. C#
// inherits both and prefers neither, so the interface over them declares the method again: the plain one always did, and
// the witness interface a pointer is called through does too. Without it a call was ambiguous (CS0121).
type source interface {
	Next() int
	Close() error
}

type sink interface {
	Put(n int)
	Close() error
}

type pipe interface {
	source
	sink
}

// deep has Close from three declarations, over two levels, and source's both directly and through pipe.
type deep interface {
	pipe
	source
	named
}

type named interface {
	Name() string
	Close() error
}

// respelled declares the method itself beside the two.
type respelled interface {
	source
	sink
	Close() error
}

type converts[T any] interface {
	Convert(T) T
	Close() error
}

type measures[T any] interface {
	Convert(T) T
	Len() int
}

type generic[T any] interface {
	converts[T]
	measures[T]
}

type queue struct {
	items  []int
	closed int
}

func (q *queue) Next() int               { n := q.items[0]; q.items = q.items[1:]; return n }
func (q *queue) Put(n int)               { q.items = append(q.items, n) }
func (q *queue) Close() error            { q.closed++; return fmt.Errorf("closed %d", q.closed) }
func (q *queue) Name() string            { return "queue" }
func (q *queue) Convert(s string) string { return s + "!" }
func (q *queue) Len() int                { return len(q.items) }

type fixed struct{ n int }

func (f fixed) Next() int    { return f.n }
func (f fixed) Put(int)      {}
func (f fixed) Close() error { return fmt.Errorf("fixed %d", f.n) }

type channel[S pipe] struct{ s S }

func (c channel[S]) send(n int) error      { c.s.Put(n); return c.s.Close() }
func (c *channel[S]) closer() func() error { return c.s.Close }

type tunnel[S deep] struct {
	channel[S]
	other S
}

func (t tunnel[S]) all() string {
	return fmt.Sprint(t.send(1), t.other.Close(), t.other.Name(), t.closer()())
}

func drain[S pipe](s S) error        { s.Put(7); _ = s.Next(); return onlySource(s) }
func onlySource[S source](s S) error { return s.Close() }
func through[S deep](s S) string {
	return fmt.Sprint(s.Close(), tunnel[S]{channel[S]{s}, s}.all(), drain(s))
}
func redeclared[S respelled](s S) error   { s.Put(1); return s.Close() }
func texts[S generic[string]](s S) string { return fmt.Sprint(s.Convert("q"), s.Len(), s.Close()) }

func twice() {
	q := &queue{}
	fmt.Println("twice", through(q))
	fmt.Println("twice", drain(q), redeclared(q), texts(q))
	fmt.Println("twice", drain(fixed{4}), redeclared(fixed{5}), channel[fixed]{fixed{6}}.send(1))
	fmt.Println("twice", drain[pipe](fixed{7}), through[deep](q), channel[pipe]{q}.send(2))
}
