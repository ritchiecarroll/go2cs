package main

import (
	"fmt"

	"alc3/lib"
)

type Messager = interface{ Message() string }
type Again = Messager

type Setter = interface {
	Messager
	Set(string)
}

type note struct{ text string }

func (n *note) Message() string { return "note " + n.text }
func (n *note) Set(s string)    { n.text = s }
func (n *note) Size() int       { return len(n.text) }

type word string

func (w word) Message() string { return "word " + string(w) }
func (w word) Size() int       { return len(w) }

func one[T Messager](item T) string { return item.Message() }

func keep[T Messager](item T) T { return item }

func each[T Messager](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func list[T Again](items []T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func set[T Setter](item T, s string) string {
	item.Set(s)
	return item.Message()
}

func with[T Messager](item T, f func(T) string) string { return f(item) }

func made[T Messager]() string {
	var zero T
	return fmt.Sprintf("%T", zero)
}

type box[T Messager] struct{ item T }

func (b box[T]) show() string { return b.item.Message() }

type list2[T Messager] struct{ items []T }

func (l *list2[T]) add(item T) { l.items = append(l.items, item) }

func main() {
	a, b := &note{"a"}, &note{"bc"}
	fmt.Println(one(a), one(word("w")), keep(b).Message(), keep(b) == b, each(a, b), each(word("x"), word("y")))
	fmt.Println(list([]*note{a, b}), list([]word{"p", "q"}))
	fmt.Println(set(a, "changed"), a.text)
	fmt.Println(with(b, func(n *note) string { return n.text + "!" }))
	fmt.Println(made[*note](), made[word]())
	fmt.Println(box[word]{"in"}.show())
	l := &list2[word]{}
	l.add("one")
	l.add("two")
	fmt.Println(len(l.items), l.items[1])
	fmt.Println(lib.Total(a, b), lib.Total(word("abc")), lib.First(a, b).text, lib.First(word("zz"), "y"))
	fmt.Println(lib.Hold(word("held")).Size(), lib.Join("-", []*note{a, b}), lib.Join("-", []word{"k"}))
	each2 := each[*note]
	fmt.Println(each2(a), one[Messager](a), each[Messager](a, word("m")))
}
