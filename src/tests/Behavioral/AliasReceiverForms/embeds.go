package main

import "fmt"

// A struct embeds a type through an ALIAS. The embed has the alias's name, and the methods it gives are the type's, whether they
// are declared through the type's name or the alias's. Held as an interface, the outer struct must call those, and not the
// method of an interface that the type embeds itself, nor that of an embed one level further down.

type namer interface{ Name() string }
type labeler interface{ Label() string }
type named interface {
	namer
	labeler
}

type said string

func (s said) Name() string  { return "said " + string(s) }
func (s said) Label() string { return "label " + string(s) }

// over declares both methods of the interface it embeds, one of them through the alias.
type over struct{ named }
type overAlias = over
type overChain = overAlias

func (o overAlias) Name() string { return "over's Name" }
func (o *over) Label() string    { return "over's Label" }

// direct's receiver is a pointer that its method uses as one.
type direct struct {
	named
	n int
}
type directAlias = direct

func (d *directAlias) Name() string {
	p := &d.n
	*p++
	return fmt.Sprint("direct's Name ", d.n)
}

type box[T any] struct{ v T }

func (b *box[T]) Name() string { return fmt.Sprintf("box of %T", b.v) }
func (b box[T]) Label() string { return "box's Label" }

type intBox = box[int]
type boxOf[T any] = box[T]

type (
	byAlias        struct{ overAlias }
	byChain        struct{ overChain }
	byName         struct{ over }
	byPointer      struct{ *overAlias }
	byDirect       struct{ directAlias }
	byDirectPtr    struct{ *directAlias }
	byBox          struct{ intBox }
	byBoxPtr       struct{ *intBox }
	byBoxOf        struct{ boxOf[string] }
	generic[T any] struct{ *boxOf[T] }
)

type deep struct{ said }
type empty struct{}

// The alias's method is nearer than deep's.
type beside struct {
	deep
	*empty
	*intBox
}
type besideOver struct {
	deep
	*empty
	*overAlias
}

func tell(name string, v any, l namer) {
	n, ok := v.(namer)
	fmt.Print(name, ": ", l.Name(), ", ", ok)
	if ok {
		fmt.Print(", ", n.Name())
	}
	if l, ok := v.(labeler); ok {
		fmt.Print(", ", l.Label())
	}
	fmt.Println()
}

func embeds() {
	o := over{said("inner")}
	a, c, n, p := byAlias{o}, byChain{o}, byName{o}, byPointer{&o}
	tell("alias", a, a)
	tell("alias pointer", &a, &a)
	tell("chain", c, c)
	tell("chain pointer", &c, &c)
	tell("name", n, n)
	tell("name pointer", &n, &n)
	tell("pointer", p, p)
	tell("pointer pointer", &p, &p)

	d := byDirect{direct{named: said("inner")}}
	dp := byDirectPtr{&directAlias{named: said("inner")}}
	tell("direct pointer", &d, &d)
	tell("direct by pointer", dp, dp)
	tell("direct by pointer, pointer", &dp, &dp)

	b, bp, bo, g := byBox{}, byBoxPtr{&intBox{}}, byBoxOf{}, generic[bool]{&box[bool]{}}
	tell("box pointer", &b, &b)
	tell("box by pointer", bp, bp)
	tell("box by pointer, pointer", &bp, &bp)
	tell("generic alias pointer", &bo, &bo)
	tell("in a generic struct", g, g)
	tell("in a generic struct, pointer", &g, &g)

	s := beside{deep: deep{said("deep")}, intBox: &intBox{}}
	t := besideOver{deep: deep{said("deep")}, overAlias: &o}
	tell("beside a deeper one", s, s)
	tell("beside a deeper one, pointer", &s, &s)
	tell("over beside a deeper one", t, t)
	tell("over beside a deeper one, pointer", &t, &t)
}
