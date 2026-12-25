package main

import (
	"fmt"
	"time"
)

type count int
type small uint8
type ratio float64
type half float32
type letter rune
type wave complex128
type addr uintptr
type deep count
type same = count

func (c count) String() string  { return fmt.Sprintf("count(%d)", int(c)) }
func (l letter) String() string { return "letter " + string(rune(l)) }

const big = 1 << 40
const seven = 7
const pi = 3.25
const ch = 'q'

type holder struct {
	back func(int) time.Duration
	next func() count
}

func take(f func(int) time.Duration) time.Duration { return f(3) }
func takeCount(f func() count) count               { return f() }
func describe(v any) string                        { return fmt.Sprintf("%T %v", v, v) }
func kind(v any) string                            { return fmt.Sprintf("%T", v) }

func made() func() count {
	f := func() count { return 5 }
	return f
}

func main() {
	// Passed where the parameter has the func type: the form of the cure.
	backoff := func(int) time.Duration { return 0 }
	fmt.Println("duration passed", take(backoff))
	second := func(n int) time.Duration {
		if n > 2 {
			return 1000000000
		}
		return 0
	}
	fmt.Println("two arms", take(second))

	// Used as a value: these build today.
	one := func() count { return 1 }
	other := one
	fmt.Println("copied", other(), describe(other()))
	fmt.Println("as any", kind(one), describe(one()))
	fmt.Printf("verb %T %v\n", one, one())
	list := []any{one}
	fmt.Println("in a slice", kind(list[0]))
	h := holder{next: one}
	fmt.Println("field", h.next(), describe(h.next()))
	fmt.Println("returned", made()(), describe(made()()))

	// Each kind of literal arm and of defined result.
	neg := func() count { return -1 }
	pos := func() count { return +2 }
	hex := func() small { return 0x10 }
	oct := func() small { return 0o17 }
	flt := func() ratio { return 1.5 }
	whole := func() ratio { return 2 }
	exp := func() half { return 1e3 }
	char := func() letter { return 'a' }
	charCount := func() count { return 'b' }
	img := func() wave { return 2i }
	ptr := func() addr { return 4096 }
	nested := func() deep { return 3 }
	alias := func() same { return 6 }
	dur := func() time.Duration { return 1500 }
	month := func() time.Month { return 3 }
	all := []any{neg, pos, hex, oct, flt, whole, exp, char, charCount, img, ptr, nested, alias, dur, month}
	fmt.Println("kinds", describe(neg()), describe(pos()), describe(hex()), describe(oct()), describe(flt()), describe(whole()),
		describe(exp()), describe(char()), describe(charCount()), describe(img()), describe(ptr()), describe(nested()),
		describe(alias()), describe(dur()), describe(month()))
	for i, f := range all {
		fmt.Printf("%d %T\n", i, f)
	}

	// A named constant without a type as the arm.
	large := func() count { return big }
	sev := func() small { return seven }
	p := func() ratio { return pi }
	q := func() letter { return ch }
	consts := []any{large, sev, p, q}
	fmt.Println("constants", describe(large()), describe(sev()), describe(p()), describe(q()))
	for i, f := range consts {
		fmt.Printf("%d %T\n", i, f)
	}

	// Mixed arms: a literal and a value of the type.
	c := count(9)
	mixed := func(b bool) count {
		if b {
			return c
		}
		return 0
	}
	keep := mixed
	fmt.Println("mixed", keep(true), keep(false), kind(keep))

	// Parameters, and a literal inside a literal.
	scale := func(n int, f ratio) ratio { return 2 }
	outer := func() func() count { return func() count { return 8 } }
	fmt.Println("parameters", kind(scale), scale(1, 2), kind(outer()), outer()())

	// Reassigned, compared with nil, sent.
	var slot func() count
	slot = func() count { return 4 }
	ch2 := make(chan func() count, 1)
	ch2 <- func() count { return 11 }
	got := <-ch2
	fmt.Println("slot", slot(), slot != nil, got(), takeCount(slot), takeCount(func() count { return 12 }))
	hh := holder{back: func(int) time.Duration { return 2000 }}
	fmt.Println("field literal", hh.back(1), take(hh.back))
}
