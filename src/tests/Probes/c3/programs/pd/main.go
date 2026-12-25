package main

import "fmt"

type namer interface{ name() string }

type leaf struct{ s string }

func (l *leaf) name() string { return l.s }

type mid struct{ leaf }

// name is at depth 1 through *leaf, and at depth 2 through mid.
type top struct {
	*leaf
	mid
}

type outer struct{ *top }

// The two embeds in the other order.
type pot struct {
	mid
	*leaf
}

type viaValue struct{ top }

func main() {
	t := &top{&leaf{"near"}, mid{leaf{"far"}}}
	fmt.Println(t.name(), namer(t).name(), namer(*t).name())
	o := &outer{t}
	fmt.Println(o.name(), namer(o).name(), namer(*o).name())
	p := &pot{mid{leaf{"far"}}, &leaf{"near"}}
	fmt.Println(p.name(), namer(p).name(), namer(*p).name())
	v := &viaValue{*t}
	fmt.Println(v.name(), namer(v).name(), namer(*v).name())
}
