package main

import (
	"fmt"

	"example.com/p3/ref"
)

type Adapter = ref.TypeAdapter

type plain struct{ n int }

func (p *plain) NativeToValue(v any) string { p.n++; return fmt.Sprint("<", v, ">", p.n) }

type baseList struct {
	Adapter
	size int
}

func (b *baseList) Size() int { return b.size }

// The alias embed sits below a POINTER embed, and one level further.
type mutableList struct {
	*baseList
	more []string
}

type wrapped struct {
	mutableList
	tag string
}

type byValue struct{ baseList }

// Two embeds declare it at one depth: only the shallower one of the outer struct is promoted.
type other struct{ Adapter }

type nearer struct {
	*baseList
	Adapter
}

func use(a Adapter, v any) string { return a.NativeToValue(v) }

func main() {
	p := &plain{}
	b := &baseList{p, 2}
	m := &mutableList{b, nil}
	w := wrapped{*m, "t"}
	fmt.Println(use(b, 1), use(m, 2), use(*m, 3), use(w, 4), use(&w, 5), use(byValue{*b}, 6))
	fmt.Println(m.NativeToValue("m"), w.NativeToValue("w"), m.Size(), w.Size())
	n := nearer{&baseList{&plain{100}, 1}, p}
	fmt.Println(use(n, 7), use(&n, 8), n.baseList.NativeToValue(9))
	m.Adapter = &plain{50}
	fmt.Println(use(b, 1), use(w, 1), b.Adapter == m.Adapter)
	var i any = m
	_, ok := i.(ref.TypeAdapter)
	fmt.Println(ok, use(other{p}, 0))
	defer func() { fmt.Println("nil embed:", recover() != nil) }()
	use(&mutableList{}, 1)
}
