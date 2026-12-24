package main

import (
	"errors"
	"fmt"

	"ForeignAnonInterfaceAliasAlias/inner"
	"ForeignAnonInterfaceAliasAlias/mid"
)

// cockroachdb/errors: `type SafeMessager = redact.SafeMessager`, an alias of another package's alias of an unnamed
// interface type.
type Messager = mid.Messager

// Pair skips the package between.
type Pair = inner.Pair

type None = mid.None

// A defined type over the alias, and a struct that embeds and holds it.
type Named Messager

type holder struct {
	Messager
	list  []Messager
	byKey map[string]Pair
	next  *holder
}

type note struct{ text string }

func (n *note) Message() string { return "note " + n.text }

func (n *note) Set(s string) string {
	old := n.text
	n.text = s
	return old
}

func (n *note) Error() string { return "error " + n.text }

func say(m Messager, more ...Messager) (out string) {
	out = mid.Describe(m)
	for _, m := range more {
		out += " " + mid.Describe(m)
	}
	return out
}

func pick(first bool, a, b Messager) Messager {
	if first {
		return a
	}
	return b
}

func kind(v any) string {
	switch v := v.(type) {
	case Pair:
		return "pair " + v.Message()
	case Messager:
		return "messager " + v.Message()
	case nil:
		return "nil"
	}
	return "other"
}

func each[T Messager](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func main() {
	n := &note{"one"}
	var m Messager = n
	var p Pair = n
	fmt.Println(say(nil), say(m), say(p, mid.Text("two"), m))
	fmt.Println(p.Set("three"), m.Message(), m == Messager(p), pick(false, m, mid.Text("four")).Message())

	h := holder{Messager: p, list: []Messager{m, mid.Text("five")}, byKey: map[string]Pair{"k": p}}
	h.next = &holder{Messager: h.list[1]}
	fmt.Println(h.Message(), h.next.Message(), len(h.list), h.byKey["k"].Set("six"), h.list[0].Message())

	fmt.Println(kind(n), "|", kind(mid.Text("seven")), "|", kind(nil), "|", kind(8))

	v, ok := any(n).(Messager)
	_, isPair := any(mid.Text("")).(Pair)
	fmt.Println(v.Message(), ok, isPair)

	var err error = fmt.Errorf("wrapped: %w", n)
	var found Messager
	fmt.Println(errors.As(err, &found), found.Message())

	f := m.Message
	n.text = "nine"
	var d Named = mid.Text("ten")
	var none None = d
	fmt.Println(f(), Messager.Message(n), d.Message(), none.(Messager).Message())
	fmt.Println(each[Messager](n, mid.Text("eleven")), each(n))
	fmt.Printf("%T %T\n", h.list, h.byKey)

	made := func() Messager { return n }
	ch := make(chan Messager, 1)
	ch <- made()
	fmt.Println((<-ch).Message())
}
