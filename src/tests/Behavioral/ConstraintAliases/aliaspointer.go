package main

import "fmt"

// Messager is an alias of an interface that has no name of its own. As a constraint of a generic function it takes a
// pointer, whose methods reach the function as the named interface's do: without that C# has no conversion from the
// pointer to the interface (CS0311).
type Messager = interface{ Message() string }

type MessagerAgain = Messager

type Setter = interface {
	Messager
	Set(string)
}

type note struct{ text string }

func (n *note) Message() string { return "note " + n.text }
func (n *note) Set(s string)    { n.text = s }

type word string

func (w word) Message() string { return "word " + string(w) }

func one[T Messager](item T) string { return item.Message() }

func same[T Messager](item T) T { return item }

func each[T Messager](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func list[T MessagerAgain](items []T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func change[T Setter](item T, s string) string {
	item.Set(s)
	return item.Message()
}

func with[T Messager](item T, f func(T) string) string { return f(item) }

type stack[T Messager] struct{ items []T }

func (s *stack[T]) push(item T) { s.items = append(s.items, item) }

func aliasPointer() {
	a, b := &note{"a"}, &note{"b"}
	fmt.Println(one(a), one(word("w")), same(b) == b, each(a, b), each(word("x"), word("y")))
	fmt.Println(list([]*note{a, b}), list([]word{"p", "q"}))
	fmt.Println(change(a, "changed"), a.text, with(b, func(n *note) string { return n.text + "!" }))
	s := &stack[word]{}
	s.push("one")
	fmt.Println(len(s.items), s.items[0])
	pair := each[*note]
	fmt.Println(pair(a, b), one[Messager](a), each[Messager](a, word("m")))
}
