// Converting between two interfaces whose C# declarations do not inherit one another goes through a generated
// adapter. A nil source must convert to a nil target at every site, a typed nil inside the source must not, a nil func
// in an interface stays a typed non-nil, and converting back (either spelling) must find the original dynamic value:
// ==, the type switch, assertions and %T all see it.

package main

import (
	"fmt"
	"io"
	"strings"
)

// Reader1 has io.Reader's method set but does not embed it, so in C# neither interface inherits the other.
type Reader1 interface {
	Read(p []byte) (int, error)
}

type holder struct{ R Reader1 }

type Runner interface{ lock() string }

type F func() string

func (f F) lock() string { return "F" }

func take(l Reader1) bool { return l == nil }

func give(r io.Reader) Reader1 { return r }

func main() {
	// A nil source interface converts to a nil target interface, at every conversion site.
	var r io.Reader
	var l Reader1 = r
	fmt.Println("var nil:", l == nil)
	l = r
	fmt.Println("assign nil:", l == nil)
	fmt.Println("conv nil:", Reader1(r) == nil)
	fmt.Println("arg nil:", take(r))
	fmt.Println("return nil:", give(r) == nil)
	h := holder{R: r}
	fmt.Println("field nil:", h.R == nil)
	s := []Reader1{r}
	fmt.Println("elem nil:", s[0] == nil)

	// A typed nil pointer inside the source is NOT a nil interface, at every spelling.
	var sp *strings.Reader
	r = sp
	var tl Reader1 = r
	fmt.Println("typed nil var:", tl == nil)
	tl = r
	fmt.Println("typed nil assign:", tl == nil)
	fmt.Println("typed nil conv:", Reader1(r) == nil)
	fmt.Println("typed nil arg:", take(r))
	fmt.Println("typed nil return:", give(r) == nil)
	th := holder{R: r}
	fmt.Println("typed nil field:", th.R == nil)
	ts := []Reader1{r}
	fmt.Println("typed nil elem:", ts[0] == nil)
	tp, ok0 := tl.(*strings.Reader)
	fmt.Println("typed nil assert:", ok0, tp == nil)

	// Control: a nil func value converted to an interface is a typed non-nil.
	var f F
	var x Runner = f
	fmt.Println("func nil:", x == nil)

	// Non-nil source: the way back, both spellings.
	sr := strings.NewReader("abc")
	r = sr
	l = r
	fmt.Println("nonnil:", l != nil)
	back := io.Reader(l)
	fmt.Println("conv back eq:", back == r)
	var back2 io.Reader = l
	fmt.Println("assign back eq:", back2 == r)
	l2 := Reader1(back)
	fmt.Println("double eq:", l2 == l)
	fmt.Println("iface eq:", interface{}(l) == interface{}(r))

	// Type switch and assertions see the dynamic value.
	switch v := l.(type) {
	case *strings.Reader:
		fmt.Println("switch:", v.Len())
	default:
		fmt.Printf("switch: other %T\n", v)
	}
	got, ok := l.(*strings.Reader)
	fmt.Println("assert concrete:", ok, got == sr)
	_, ok = l.(io.ByteReader)
	fmt.Println("assert iface:", ok)
	_, ok = back.(Reader1)
	fmt.Println("assert back:", ok)
	fmt.Printf("%%T: %T %T\n", l, back)

	// Behaviour through the adapter.
	buf := make([]byte, 2)
	n, _ := l.Read(buf)
	fmt.Println("read:", n, string(buf[:n]))
}
