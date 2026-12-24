package main

import (
	"fmt"
	"time"

	"ForeignValueTypeConstraint/lib"
	"ForeignValueTypeConstraint/lib/hand"
	"ForeignValueTypeConstraint/lib/mid"
)

type small int16

func (s small) String() string { return fmt.Sprint("small", int16(s)) }

type box struct{ a, b, c int64 }

func (b *box) String() string { return fmt.Sprint("box", b.a) }

// middle calls through a package that hands its S on, with values, pointers and interfaces.
func middle() {
	fmt.Println(mid.Report(small(3)), mid.Report(&box{a: 1}), mid.Report(3*time.Second), mid.Report(fmt.Stringer(small(4))))
	fmt.Println(mid.All(small(3), small(5)), mid.All(time.Second, time.Minute))
	fmt.Println(mid.Pick([]time.Duration{time.Hour, 2})+1, int16(mid.Pick([]small{7, 2}))+1)
	fmt.Println(mid.Tail([]time.Duration{time.Hour, 2}))
	fmt.Println(mid.Tail([]fmt.Stringer{time.Hour, nil}))
	fmt.Println(mid.Keep([]fmt.Stringer{time.Hour, nil}) == nil, mid.Keep([]*box{{a: 1}, nil}) == nil, mid.Keep([]small{4}))
	name, join, last := mid.Funcs(time.Hour)
	fmt.Println(name(time.Second), join(time.Hour, 1))
	fmt.Println(last([]time.Duration{4, 5}))
	fmt.Println(lib.DotSize(time.March), lib.DotSize(small(1)), lib.From[time.Duration](7), lib.RenamedSize(time.May), lib.RenamedSize(small(2)))
}

func (s small) Extra() int { return int(s) * 2 }

type count int

func (c count) String() string { return fmt.Sprint("count", int(c)) }

type opt struct{ set bool }

func (o *opt) String() string { return fmt.Sprint("opt", o != nil && o.set) }

// text has the methods of hand's constraints and is another interface.
type text interface {
	String() string
	Extra() int
}

func here[S interface{ String() string }](s S) string { return lib.Name(s) }

// handed calls through a package whose own constraints do not name lib's interface.
func handed() {
	fmt.Println(hand.Pointer(box{a: 1}), hand.Pointer(opt{true}), hand.Nil[opt]())
	joined, last := hand.Pointers(box{a: 1}, box{a: 2, c: 3})
	fmt.Println(joined, last.c)
	fmt.Println(hand.Written(small(3)), hand.Written(time.Second), hand.Written(fmt.Stringer(small(4))))
	fmt.Println(hand.Local(small(3)), hand.Local(time.Second), hand.Wide(small(4)))
	fmt.Println(hand.Number(count(6)))
	fmt.Println(hand.Back([]small{1, 2})+1, hand.Back([]time.Duration{1, 2})+1)
	fmt.Println(hand.Value[small]()(2), hand.Value[time.Duration]()(2))
	fmt.Println(hand.Holder[small]{V: 7}.Name(), hand.Holder[time.Duration]{V: 7}.Name(), here(small(8)), here(time.Hour))
	var t text = small(9)
	fmt.Println(hand.Written(t), hand.Local(t), hand.Wide(t), hand.Back([]text{t, nil}).Extra(), hand.Back([]fmt.Stringer{t, nil}))
	fmt.Println(lib.Describe(t), lib.Join([]text{t, small(10)}), lib.Pick(false, t, nil) == nil, lib.Kind(t))
}
