package main

import (
	"fmt"
	"time"

	"ForeignValueTypeConstraint/lib"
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
