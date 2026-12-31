package main

import (
	"fmt"
	"io"
	"strings"
)

type leg struct{ n int }

func (l leg) M(a any) { fmt.Println("leg", l.n, a) }

func take(ms []interface{ M(any) }) int { return len(ms) }

func takeEmbed(ms []interface{ mover }) int { return len(ms) }

// One interface type that embeds a named interface in one place and writes its methods out in another.
func embedSpellings() {
	var a any = []interface{ mover }{leg{1}}
	b, ok := a.([]interface{ M(any) })
	fmt.Println(ok, len(b))
	if ok {
		b[0].M("x")
	}
	var c any = []interface{ M(any) }{leg{2}}
	_, ok = c.([]interface{ mover })
	fmt.Println(ok)

	switch c.(type) {
	case []interface{ mover }:
		fmt.Println("embeds")
	default:
		fmt.Println("no")
	}

	s := []interface{ mover }{leg{3}, leg{4}}
	var t []interface{ M(any) } = s
	t[1].M("y")
	fmt.Println(take(s), takeEmbed(t))

	var mv mover = s[0]
	mv.M("z")
	mv = t[0]
	mv.M("w")

	mp := map[string]interface{ mover }{"a": leg{5}}
	var mq map[string]interface{ M(any) } = mp
	mq["a"].M("v")

	f := func(x interface{ mover }) { x.M("f") }
	var g func(interface{ M(any) }) = f
	g(leg{6})

	var r any = []interface{ io.Reader }{strings.NewReader("abc")}
	rs, ok := r.([]interface {
		Read(p []byte) (n int, err error)
	})
	fmt.Println(ok, len(rs))
	var rw []interface {
		io.Reader
		io.Writer
	}
	var rw2 []io.ReadWriter
	var arw any = rw
	_, ok1 := arw.([]io.ReadWriter)
	_, ok2 := any(rw2).([]interface {
		io.Reader
		io.Writer
	})
	_, ok3 := arw.([]interface {
		Read(p []byte) (n int, err error)
		io.Writer
	})
	fmt.Println(ok1, ok2, ok3)
	fmt.Println(has[Set[interface{ mover }]](Set[interface{ M(any) }]{}), has[chan interface{ mover }](make(chan interface{ M(any) })))

	fmt.Printf("%T %T\n", a, c)
}

// Exported declarations over one spelling, an unexported interface in the other.
type Rows []interface{ M(any) }

var Shown []interface{ mover }

func Take(m interface{ mover }) { m.M("take") }

type both interface{ M(any) }

func two(x interface{ mover }, y interface{ both }) {
	y = x
	x = y
	var b both = x
	b.M("two")
	x.M("x")
}

type nest struct {
	F interface{ mover }
	G func(interface{ M(any) }) []interface{ both }
}

func nestedEmbedSpellings() {
	var a any = struct{ F []interface{ mover } }{}
	_, ok := a.(struct{ F []interface{ M(any) } })
	n := nest{G: func(x interface{ mover }) []interface{ mover } { return []interface{ M(any) }{x} }}
	n.F = leg{7}
	n.G(n.F)[0].M("n")
	var r Rows = Shown
	r = append(r, n.F)
	Shown = r
	Shown[0].M("shown")
	Take(r[0])
	two(r[0], r[0])
	fmt.Println(ok, len(r))
	fmt.Printf("%T %T\n", n.F, n.G)
	var hidden interface {
		mover
		hid()
	}
	var hidden2 interface {
		M(any)
		hid()
	} = hidden
	fmt.Println(hidden2 == nil)
}
