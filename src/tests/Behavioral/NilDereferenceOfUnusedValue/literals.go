package main

import (
	"fmt"
	"strings"
	"sync"
)

// A func literal that calls a pointer method on a nil pointer of the function around it: the arguments run, then the
// method, which panics only where it reads through its receiver.

type table struct {
	rows []int
	line [5]int
	n    int
}

func at(i int) int { fmt.Print("at", i, " "); return i }

func (t *table) kind() string        { return "table" }
func (t *table) quiet(i int) int     { fmt.Print("quiet "); return i }
func (t *table) row(i int) int       { fmt.Print("row "); return t.rows[i] }
func (t *table) one(i int) *[5]int   { fmt.Print("one "); return &t.line }
func (t *table) fresh(i int) *[2]int { r := [2]int{t.n, i}; return &r }
func (t *table) isNil(i int) bool    { return t == nil }
func (t *table) self(i int) *table   { fmt.Print("self "); return t }
func (t *table) copied(i int) int    { fmt.Print("copied "); u := *t; return u.n + i }
func (t *table) add(i int) *table    { t.n += i; return t }
func (t *table) sum(is ...int) int   { return len(is) }

type list[T any] struct {
	v    T
	next *list[T]
}

func (l *list[T]) empty(i int) bool  { fmt.Print("empty "); return l == nil }
func (l *list[T]) name(i int) string { fmt.Print("name "); return "list" }
func (l *list[T]) get(i int) T       { fmt.Print("get "); return l.v }

func in(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func literal(t *table) {
	in("kind", func() { fmt.Print(t.kind(), " ") })
	in("quiet", func() { fmt.Print(t.quiet(at(1)), " ") })
	in("row", func() { fmt.Print(t.row(at(1)), " ") })
	in("one", func() { fmt.Print(len(t.one(at(1))), " ") })
	in("fresh", func() { fmt.Print(len(t.fresh(at(1))), len(*t.fresh(at(2))), " ") })
	in("range", func() {
		for i := range t.fresh(at(1)) {
			fmt.Print(i, " ")
		}
	})
	in("isNil", func() { fmt.Print(t.isNil(at(1)), " ") })
	in("self", func() { fmt.Print(t.self(at(1)).quiet(at(2)), " ") })
	in("copied", func() { fmt.Print(t.copied(at(1)), " ") })
	in("add", func() { fmt.Print(t.add(at(1)).add(at(2)).n, " ") })
	in("sum", func() { fmt.Print(t.sum(at(1), at(2)), " ") })
	in("paren", func() { fmt.Print((t).quiet(at(1)), " ") })
	in("nested", func() { func() { fmt.Print(t.quiet(at(1)), " ") }() })
	in("statement", func() { t.quiet(at(1)) })
	in("condition", func() {
		if t.quiet(at(1)) == 1 && t.quiet(at(2)) == 2 {
			fmt.Print("both ")
		}
	})
	in("value", func() { f := t.quiet; fmt.Print(f(at(1)), " ") })
	in("defer", func() { defer t.quiet(at(1)); fmt.Print("body ") })
	in("go", func() {
		var g sync.WaitGroup
		g.Add(1)
		go func() { defer g.Done(); fmt.Print(t.quiet(at(1)), " ") }()
		g.Wait()
	})
	in("shadow", func() {
		t := t
		fmt.Print(t.quiet(at(1)), " ")
		func(t *table) { fmt.Print(t.quiet(at(2)), " "); func() { fmt.Print(t.quiet(at(3)), " ") }() }(nil)
	})
}

// The receiver of the method around the literal is the same.
func (t *table) around() (r string) {
	in("receiver", func() { fmt.Print(t.quiet(at(1)), " ") })
	in("receiver row", func() { fmt.Print(t.row(at(1)), " ") })
	defer func() { r += t.kind() }()
	return "around "
}

func repointed(t *table) {
	in("repointed", func() { t = nil; fmt.Print(t.quiet(at(1)), " ") })
	in("repointed row", func() { fmt.Print(t.row(at(1)), " ") })
	fmt.Println(t == nil)
}

func addressed(t *table) {
	p := &t
	in("addressed", func() { fmt.Print(t.quiet(at(1)), *p == t, " ") })
}

func generic[T any](l *list[T]) {
	in("empty", func() { fmt.Print(l.empty(at(1)), " ") })
	in("name", func() { fmt.Print(l.name(at(1)), " ") })
	in("get", func() { fmt.Print(l.get(at(1)), " ") })
}

func library(b *strings.Builder, m *sync.Mutex) {
	in("builder", func() { b.WriteString(fmt.Sprint(at(1))); fmt.Print(b.String(), " ") })
	in("mutex", func() { m.Lock(); defer m.Unlock(); fmt.Print("locked ") })
}

func literals() {
	for _, t := range []*table{nil, {rows: []int{4, 5}, n: 3}} {
		literal(t)
		fmt.Println(t.around())
		repointed(t)
		addressed(t)
	}
	literal(nil)
	generic[int](nil)
	generic(&list[string]{v: "s"})
	library(nil, nil)
	library(new(strings.Builder), new(sync.Mutex))
}
