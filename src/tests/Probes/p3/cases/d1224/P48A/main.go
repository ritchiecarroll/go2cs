// A pointer named like a package the file imports, given another pointer: the places the two helpers could differ.
package main

import (
	"bytes"
	"container/list"
	"fmt"
)

type node struct {
	v    int
	next *node
}

// 1: a parameter, a plain assignment, in parentheses, and in a pair
func param(bytes *bytes.Buffer, alt *bytes.Buffer) string {
	bytes.WriteString("a")
	bytes = alt
	bytes.WriteString("b")
	(bytes) = alt
	bytes.WriteString("c")
	bytes, alt = alt, bytes
	bytes.WriteString("d")
	return bytes.String()
}

// 2: the receiver, in a loop's post statement and in its body
func (list *node) sum() (n int) {
	for ; list != nil; list = list.next {
		n += list.v
	}
	return n
}
func (list *node) last() int {
	for list.next != nil {
		list = list.next
	}
	return list.v
}

// 3: a named result
func result(alt *bytes.Buffer) (bytes *bytes.Buffer) {
	bytes = alt
	bytes.WriteString("r")
	if bytes.Len() > 100 {
		bytes = nil
	}
	return
}

// 4: a local of the parameter's name, below it
func shadow(bytes *bytes.Buffer, alt *bytes.Buffer, c bool) string {
	bytes.WriteString("p")
	if c {
		bytes := alt
		bytes.WriteString("l")
		bytes = alt
		bytes.WriteString("m")
	}
	bytes.WriteString("q")
	return bytes.String() + "/" + alt.String()
}

// 5: a select, and a receive with ok
func choose(bytes *bytes.Buffer, ch chan *bytes.Buffer) string {
	bytes.WriteString("s")
	select {
	case bytes = <-ch:
		bytes.WriteString("t")
	default:
		bytes.WriteString("none")
	}
	var ok bool
	bytes, ok = <-ch
	bytes.WriteString("u")
	return fmt.Sprint(bytes.String(), ok)
}

// 6: inside a function literal, and after it
func literal(bytes *bytes.Buffer, alt *bytes.Buffer) string {
	func() {
		bytes = alt
		bytes.WriteString("in")
	}()
	bytes.WriteString("out")
	return bytes.String()
}

// 7: two parameters named like packages, and a nil
func two(bytes *bytes.Buffer, fmt *node) string {
	if fmt != nil {
		fmt = fmt.next
	}
	bytes = nil
	if bytes == nil && fmt != nil {
		return "nil and next"
	}
	return "other"
}

func buf(s string) *bytes.Buffer { return bytes.NewBufferString(s) }

func main() {
	l := list.New()
	l.PushBack(1)
	a, b := buf("A"), buf("B")
	fmt.Println(1, param(a, b), a.String(), b.String(), l.Len())
	n := &node{1, &node{2, &node{3, nil}}}
	fmt.Println(2, n.sum(), n.last(), n.v)
	c := buf("C")
	fmt.Println(3, result(c).String(), c.String())
	d, e := buf("D"), buf("E")
	fmt.Println(4, shadow(d, e, true), shadow(buf("F"), buf("G"), false))
	ch := make(chan *bytes.Buffer, 2)
	ch <- buf("H")
	ch <- buf("I")
	fmt.Println(5, choose(buf("J"), ch))
	g, h := buf("K"), buf("L")
	fmt.Println(6, literal(g, h), g.String(), h.String())
	fmt.Println(7, two(buf("M"), n), two(buf("N"), nil))
}
