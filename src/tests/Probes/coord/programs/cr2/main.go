package main

import "fmt"

const (
	kUn = 5
	kFl = 2.5 * 2
	kSt = "s" + "t"
)

type Cnt int
type Tiny int8
type Wide uint64
type Dur int64
type Ratio float64
type Half float32
type Cx complex128
type Ch rune
type Text string

func (c Cnt) String() string { return fmt.Sprintf("Cnt<%d>", int(c)) }
func (x Dur) String() string { return fmt.Sprintf("Dur<%d>", int64(x)) }

type holder[T any] struct{ f func() T }

func call[T any](f func() T) T { return f() }
func pair[T, U any](f func() (T, U)) (T, U) { return f() }
func kind(v any) string {
	switch v.(type) {
	case int:
		return "int"
	case int8:
		return "int8"
	case int16:
		return "int16"
	case int32:
		return "int32"
	case int64:
		return "int64"
	case uint:
		return "uint"
	case uint8:
		return "uint8"
	case uint16:
		return "uint16"
	case uint32:
		return "uint32"
	case uint64:
		return "uint64"
	case uintptr:
		return "uintptr"
	case float32:
		return "float32"
	case float64:
		return "float64"
	case complex64:
		return "complex64"
	case complex128:
		return "complex128"
	case string:
		return "string"
	case Cnt:
		return "Cnt"
	case Tiny:
		return "Tiny"
	case Wide:
		return "Wide"
	case Dur:
		return "Dur"
	case Ratio:
		return "Ratio"
	case Half:
		return "Half"
	case Cx:
		return "Cx"
	case Ch:
		return "Ch"
	case Text:
		return "Text"
	}
	return "?"
}

func show(name string, v any) { fmt.Printf("%s %T %v %s\n", name, v, v, kind(v)) }

func part0() {
	{
		f := func() func() uintptr { return func() uintptr { return (4) } }
		show("uintptr #99", f()())
		fmt.Printf("%T\n", f())
	}
	{
		show("Ch #226", call(func() Ch { return -7 % 4 }))
	}
	{
		show("uintptr #95", func() uintptr { return 1 << 3 }())
	}
	{
		var f = func() int { return kUn + 1 }
		g := f
		show("int #9", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func() func() Ratio { return func() Ratio { return 1.5 + 1 } }
		show("Ratio #200", f()())
		fmt.Printf("%T\n", f())
	}
	{
		var f = func() int16 { return 1 << 3 }
		g := f
		show("int16 #22", g())
		fmt.Printf("%T\n", g)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() rune { return -kUn }() }()
		show("rune #116", <-c)
	}
	{
		fs := []func() Tiny{func() Tiny { return -7 % 4 }, func() Tiny { return 2 ^ 7 }}
		for _, f := range fs {
			show("Tiny #166", f())
		}
	}
	{
		show("byte #105", func() byte { return kUn }())
	}
	{
		f := func() (v byte) { return 6 | 1 }
		x := any(f())
		show("byte #107", x)
		_, ok := x.(byte)
		fmt.Println(ok)
	}
	{
		h := holder[uint16]{f: func() uint16 { return 0x1F }}
		show("uint16 #70", h.f())
	}
	{
		f := func(b bool) complex128 {
			if b {
				return 2i
			}
			return 2i
		}
		show("complex128 #146", f(true))
		show("complex128 #146", f(false))
	}
}

func part1() {
	{
		h := holder[uint32]{f: func() uint32 { return 7 % 4 }}
		show("uint32 #75", h.f())
	}
	{
		f := func(b bool) Dur {
			if b {
				return kUn
			}
			return -7 % 4
		}
		show("Dur #188", f(true))
		show("Dur #188", f(false))
	}
	{
		f := func() func() int16 { return func() int16 { return ^3 } }
		show("int16 #19", f()())
		fmt.Printf("%T\n", f())
	}
	{
		fs := []func() rune{func() rune { return 0o17 }, func() rune { return -7 / 2 }}
		for _, f := range fs {
			show("rune #117", f())
		}
	}
	{
		show("complex64 #140", call(func() complex64 { return 3 }))
	}
	{
		h := holder[rune]{f: func() rune { return 1e2 }}
		show("rune #114", h.f())
	}
	{
		f := func(n int) int8 {
			switch n {
			case 0:
				return 2.0
			case 1:
				var z int8 = -7 / 2
				return z
			}
			return -7 / 2
		}
		for i := range 3 {
			show("int8 #16", f(i))
		}
	}
	{
		var f = func() int64 { return kUn }
		g := f
		show("int64 #41", g())
		fmt.Printf("%T\n", g)
	}
	{
		show("int64 #44", call(func() int64 { return 6 / 2.0 }))
	}
	{
		a, b := pair(func() (float64, string) { return 'a', "z" })
		show("float64 #128", a)
		show("float64 #128", b)
	}
	{
		f := func() Ch { return 1e2 }
		show("Ch #222", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Ch(1e2)])
	}
	{
		f := func() func() Ratio { return func() Ratio { return -0.0 } }
		show("Ratio #194", f()())
		fmt.Printf("%T\n", f())
	}
}

func part2() {
	{
		show("float32 #124", call(func() float32 { return 7 % 4 }))
	}
	{
		f := func() (v Cx) { return 1 / 2.0 }
		x := any(f())
		show("Cx #218", x)
		_, ok := x.(Cx)
		fmt.Println(ok)
	}
	{
		show("byte #101", func() byte { return 10 - 3.0 }())
	}
	{
		f := func() Cnt { return -(3) }
		show("Cnt #162", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Cnt(-(3))])
	}
	{
		f := func() uint { return 'a' + 1 - 'a' }
		show("uint #48", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint('a' + 1 - 'a')])
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Cnt { return -7 % 4 }() }()
		show("Cnt #159", <-c)
	}
	{
		a, b := pair(func() (int32, string) { return -1 - 2, "z" })
		show("int32 #31", a)
		show("int32 #31", b)
	}
	{
		fs := []func() complex64{func() complex64 { return 2i }, func() complex64 { return kFl }}
		for _, f := range fs {
			show("complex64 #142", f())
		}
	}
	{
		show("int #8", func() int { return +5 }())
	}
	{
		show("Cx #213", call(func() Cx { return 1 + 2i }))
	}
	{
		f := func(b bool) int32 {
			if b {
				return -7 / 2
			}
			return 0o17
		}
		show("int32 #30", f(true))
		show("int32 #30", f(false))
	}
	{
		show("complex64 #138", call(func() complex64 { return kFl }))
	}
}

func part3() {
	{
		f := func() (v Half) { return 7 % 4 }
		x := any(f())
		show("Half #210", x)
		_, ok := x.(Half)
		fmt.Println(ok)
	}
	{
		h := holder[uintptr]{f: func() uintptr { return 8 >> 1 }}
		show("uintptr #98", h.f())
	}
	{
		a, b := pair(func() (int, string) { return 7 % 4, "z" })
		show("int #1", a)
		show("int #1", b)
	}
	{
		f := func() (v int64) { return 2.0 }
		x := any(f())
		show("int64 #45", x)
		_, ok := x.(int64)
		fmt.Println(ok)
	}
	{
		f := func() uint16 { return 7 % 4 }
		show("uint16 #66", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint16(7 % 4)])
	}
	{
		h := holder[Half]{f: func() Half { return 3 / 2 }}
		show("Half #209", h.f())
	}
	{
		f := func(n int) int16 {
			switch n {
			case 0:
				return 1 + 2
			case 1:
				var z int16 = kUn
				return z
			}
			return kUn
		}
		for i := range 3 {
			show("int16 #26", f(i))
		}
	}
	{
		show("uint32 #79", func() uint32 { return 1 + 2 }())
	}
	{
		h := holder[byte]{f: func() byte { return 2.0 }}
		show("byte #106", h.f())
	}
	{
		f := func() func() Tiny { return func() Tiny { return kUn } }
		show("Tiny #167", f()())
		fmt.Printf("%T\n", f())
	}
	{
		show("float32 #121", call(func() float32 { return 'a' }))
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint32 { return 9 & 12 }() }()
		show("uint32 #77", <-c)
	}
}

func part4() {
	{
		c := make(chan any, 2)
		go func() { c <- func() Tiny { return 10 - 3.0 }() }()
		show("Tiny #171", <-c)
	}
	{
		f := func(n int) Dur {
			switch n {
			case 0:
				return ^3
			case 1:
				var z Dur = 0x1F
				return z
			}
			return 0x1F
		}
		for i := range 3 {
			show("Dur #185", f(i))
		}
	}
	{
		f := func() uint32 { return 0x1F }
		show("uint32 #74", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint32(0x1F)])
	}
	{
		var f = func() rune { return 3 * (2 + 1) }
		g := f
		show("rune #109", g())
		fmt.Printf("%T\n", g)
	}
	{
		fs := []func() Wide{func() Wide { return 7 / 2 }, func() Wide { return 6 / 2.0 }}
		for _, f := range fs {
			show("Wide #181", f())
		}
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Text { return "" }() }()
		show("Text #228", <-c)
	}
	{
		f := func() float64 { return 0x1p-2 }
		show("float64 #132", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[float64(0x1p-2)])
	}
	{
		f := func() int64 { return 2 ^ 7 }
		show("int64 #43", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int64(2 ^ 7)])
	}
	{
		f := func() (v uint64) { return 1 << 3 }
		x := any(f())
		show("uint64 #83", x)
		_, ok := x.(uint64)
		fmt.Println(ok)
	}
	{
		f := func() (v int8) { return 1 + 2 }
		x := any(f())
		show("int8 #10", x)
		_, ok := x.(int8)
		fmt.Println(ok)
	}
	{
		var f = func() Tiny { return ^0 + 9 }
		g := f
		show("Tiny #172", g())
		fmt.Printf("%T\n", g)
	}
	{
		h := holder[int16]{f: func() int16 { return kUn + 1 }}
		show("int16 #23", h.f())
	}
}

func part5() {
	{
		h := holder[int32]{f: func() int32 { return 5 &^ 1 }}
		show("int32 #36", h.f())
	}
	{
		fs := []func() uint{func() uint { return 1e2 }, func() uint { return 2 ^ 7 }}
		for _, f := range fs {
			show("uint #52", f())
		}
	}
	{
		f := func() uint16 { return 1e2 }
		show("uint16 #68", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint16(1e2)])
	}
	{
		a, b := pair(func() (uint32, string) { return kUn + 1, "z" })
		show("uint32 #78", a)
		show("uint32 #78", b)
	}
	{
		f := func() uint8 { return 6 / 2.0 }
		show("uint8 #58", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint8(6 / 2.0)])
	}
	{
		h := holder[Dur]{f: func() Dur { return 2.0 }}
		show("Dur #190", h.f())
	}
	{
		show("Wide #180", call(func() Wide { return kUn + 1 }))
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint64 { return 2.0 }() }()
		show("uint64 #87", <-c)
	}
	{
		var f = func() Cx { return 2i }
		g := f
		show("Cx #214", g())
		fmt.Printf("%T\n", g)
	}
	{
		fs := []func() uint64{func() uint64 { return 1 + 2 }, func() uint64 { return 0o17 }}
		for _, f := range fs {
			show("uint64 #86", f())
		}
	}
	{
		a, b := pair(func() (float64, string) { return -0.0, "z" })
		show("float64 #134", a)
		show("float64 #134", b)
	}
	{
		show("Tiny #174", call(func() Tiny { return -7 / 2 }))
	}
}

func part6() {
	{
		f := func() (v uint) { return kUn + 1 }
		x := any(f())
		show("uint #50", x)
		_, ok := x.(uint)
		fmt.Println(ok)
	}
	{
		fs := []func() uint64{func() uint64 { return 10 - 3.0 }, func() uint64 { return 3 * (2 + 1) }}
		for _, f := range fs {
			show("uint64 #84", f())
		}
	}
	{
		f := func(n int) uint16 {
			switch n {
			case 0:
				return kUn + 1
			case 1:
				var z uint16 = 6 / 2.0
				return z
			}
			return 6 / 2.0
		}
		for i := range 3 {
			show("uint16 #65", f(i))
		}
	}
	{
		a, b := pair(func() (int8, string) { return 0o17, "z" })
		show("int8 #15", a)
		show("int8 #15", b)
	}
	{
		f := func(n int) uint {
			switch n {
			case 0:
				return 2.0
			case 1:
				var z uint = 6 / 2.0
				return z
			}
			return 6 / 2.0
		}
		for i := range 3 {
			show("uint #54", f(i))
		}
	}
	{
		a, b := pair(func() (uint64, string) { return 0b11 + 1, "z" })
		show("uint64 #89", a)
		show("uint64 #89", b)
	}
	{
		f := func() int64 { return -7 / 2 }
		show("int64 #37", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int64(-7 / 2)])
	}
	{
		show("Half #206", func() Half { return 0x1p-2 }())
	}
	{
		var f = func() string { return kSt + "!" }
		g := f
		show("string #155", g())
		fmt.Printf("%T\n", g)
	}
	{
		var f = func() Text { return kSt + "!" }
		g := f
		show("Text #229", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func(b bool) Cnt {
			if b {
				return +5
			}
			return +5
		}
		show("Cnt #164", f(true))
		show("Cnt #164", f(false))
	}
	{
		h := holder[uintptr]{f: func() uintptr { return 2.0 }}
		show("uintptr #92", h.f())
	}
}

func part7() {
	{
		f := func(n int) uint64 {
			switch n {
			case 0:
				return 0o17
			case 1:
				var z uint64 = 3 * (2 + 1)
				return z
			}
			return 3 * (2 + 1)
		}
		for i := range 3 {
			show("uint64 #85", f(i))
		}
	}
	{
		var f = func() float32 { return kUn / 2 }
		g := f
		show("float32 #125", g())
		fmt.Printf("%T\n", g)
	}
	{
		fs := []func() byte{func() byte { return (4) }, func() byte { return kFl * 2 }}
		for _, f := range fs {
			show("byte #103", f())
		}
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint16 { return 1 << 3 }() }()
		show("uint16 #67", <-c)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Ch { return -1 - 2 }() }()
		show("Ch #224", <-c)
	}
	{
		f := func() uint8 { return 10 - 3.0 }
		show("uint8 #59", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint8(10 - 3.0)])
	}
	{
		f := func() (v complex128) { return 3 }
		x := any(f())
		show("complex128 #147", x)
		_, ok := x.(complex128)
		fmt.Println(ok)
	}
	{
		f := func() int32 { return 6 | 1 }
		show("int32 #32", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int32(6 | 1)])
	}
	{
		f := func() rune { return -1 - 2 }
		show("rune #111", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[rune(-1 - 2)])
	}
	{
		f := func(b bool) Half {
			if b {
				return 'a'
			}
			return 1 << 2
		}
		show("Half #202", f(true))
		show("Half #202", f(false))
	}
	{
		a, b := pair(func() (Cnt, string) { return ^0 + 9, "z" })
		show("Cnt #160", a)
		show("Cnt #160", b)
	}
	{
		show("float32 #120", call(func() float32 { return kFl }))
	}
}

func part8() {
	{
		f := func() func() Ratio { return func() Ratio { return -(3) } }
		show("Ratio #195", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() func() Cx { return func() Cx { return (1 + 1i) * 2 } }
		show("Cx #211", f()())
		fmt.Printf("%T\n", f())
	}
	{
		show("byte #102", func() byte { return 7 % 4 }())
	}
	{
		show("Half #205", call(func() Half { return 1e-3 }))
	}
	{
		f := func() Wide { return 7 % 4 }
		show("Wide #178", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Wide(7 % 4)])
	}
	{
		var f = func() int { return kFl * 2 }
		g := f
		show("int #4", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func() Text { return "a" + "b" }
		show("Text #232", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Text("a" + "b")])
	}
	{
		var f = func() uint { return 1 << 3 }
		g := f
		show("uint #51", g())
		fmt.Printf("%T\n", g)
	}
	{
		var f = func() Wide { return ^0 + 9 }
		g := f
		show("Wide #179", g())
		fmt.Printf("%T\n", g)
	}
	{
		show("float32 #119", func() float32 { return 1.5 + 1 }())
	}
	{
		fs := []func() uintptr{func() uintptr { return 7 % 4 }, func() uintptr { return 0b11 + 1 }}
		for _, f := range fs {
			show("uintptr #97", f())
		}
	}
	{
		show("uint #46", func() uint { return 7 % 4 }())
	}
}

func part9() {
	{
		show("Cnt #165", func() Cnt { return 0x1F }())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() byte { return 0x1F }() }()
		show("byte #100", <-c)
	}
	{
		f := func() int32 { return 6 / 2.0 }
		show("int32 #35", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int32(6 / 2.0)])
	}
	{
		f := func(b bool) uint8 {
			if b {
				return 2.0
			}
			return 7 % 4
		}
		show("uint8 #56", f(true))
		show("uint8 #56", f(false))
	}
	{
		fs := []func() uint8{func() uint8 { return 7 % 4 }, func() uint8 { return 0x1F }}
		for _, f := range fs {
			show("uint8 #55", f())
		}
	}
	{
		h := holder[Ch]{f: func() Ch { return 'a' + 1 - 'a' }}
		show("Ch #221", h.f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Cnt { return 1 + 2 }() }()
		show("Cnt #161", <-c)
	}
	{
		f := func() (v uint8) { return 1 << 3 }
		x := any(f())
		show("uint8 #61", x)
		_, ok := x.(uint8)
		fmt.Println(ok)
	}
	{
		show("complex128 #151", call(func() complex128 { return 1 / 2.0 }))
	}
	{
		fs := []func() float32{func() float32 { return 3 / 2 }, func() float32 { return 1 / 2.0 }}
		for _, f := range fs {
			show("float32 #126", f())
		}
	}
	{
		show("uint32 #81", func() uint32 { return (4) }())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Half { return -(3) }() }()
		show("Half #208", <-c)
	}
}

func part10() {
	{
		c := make(chan any, 2)
		go func() { c <- func() uint { return 2 ^ 7 }() }()
		show("uint #53", <-c)
	}
	{
		var f = func() uint64 { return (4) }
		g := f
		show("uint64 #82", g())
		fmt.Printf("%T\n", g)
	}
	{
		fs := []func() Dur{func() Dur { return -kUn }, func() Dur { return 6 / 2.0 }}
		for _, f := range fs {
			show("Dur #192", f())
		}
	}
	{
		show("int16 #24", call(func() int16 { return ^0 + 9 }))
	}
	{
		f := func() Dur { return 9 & 12 }
		show("Dur #191", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Dur(9 & 12)])
	}
	{
		f := func(n int) Dur {
			switch n {
			case 0:
				return 8 >> 1
			case 1:
				var z Dur = 2 ^ 7
				return z
			}
			return 2 ^ 7
		}
		for i := range 3 {
			show("Dur #189", f(i))
		}
	}
	{
		show("Ratio #199", func() Ratio { return 0x1p-2 }())
	}
	{
		show("int64 #38", func() int64 { return 5 &^ 1 }())
	}
	{
		h := holder[Ratio]{f: func() Ratio { return 'a' }}
		show("Ratio #198", h.f())
	}
	{
		a, b := pair(func() (complex128, string) { return 1 + 2i, "z" })
		show("complex128 #144", a)
		show("complex128 #144", b)
	}
	{
		show("float64 #127", func() float64 { return kFl / 3 }())
	}
	{
		f := func() Wide { return +5 }
		show("Wide #182", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Wide(+5)])
	}
}

func part11() {
	{
		f := func(b bool) rune {
			if b {
				return 8 >> 1
			}
			return (4)
		}
		show("rune #115", f(true))
		show("rune #115", f(false))
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Dur { return 10 - 3.0 }() }()
		show("Dur #187", <-c)
	}
	{
		show("rune #113", call(func() rune { return +5 }))
	}
	{
		show("complex128 #148", func() complex128 { return (1 + 1i) * 2 }())
	}
	{
		f := func(n int) Wide {
			switch n {
			case 0:
				return 8 >> 1
			case 1:
				var z Wide = kUn
				return z
			}
			return kUn
		}
		for i := range 3 {
			show("Wide #175", f(i))
		}
	}
	{
		a, b := pair(func() (complex128, string) { return kFl, "z" })
		show("complex128 #150", a)
		show("complex128 #150", b)
	}
	{
		f := func() func() uintptr { return func() uintptr { return 5 &^ 1 } }
		show("uintptr #96", f()())
		fmt.Printf("%T\n", f())
	}
	{
		h := holder[float32]{f: func() float32 { return 1 / 2 }}
		show("float32 #118", h.f())
	}
	{
		f := func() func() int32 { return func() int32 { return 1 << 3 } }
		show("int32 #34", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() func() Ratio { return func() Ratio { return kFl / 3 } }
		show("Ratio #193", f()())
		fmt.Printf("%T\n", f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() int64 { return (4) }() }()
		show("int64 #40", <-c)
	}
	{
		f := func() (v int32) { return 2.0 }
		x := any(f())
		show("int32 #33", x)
		_, ok := x.(int32)
		fmt.Println(ok)
	}
}

func part12() {
	{
		f := func() (v Dur) { return -(3) }
		x := any(f())
		show("Dur #186", x)
		_, ok := x.(Dur)
		fmt.Println(ok)
	}
	{
		fs := []func() Cx{func() Cx { return kFl }, func() Cx { return kFl }}
		for _, f := range fs {
			show("Cx #217", f())
		}
	}
	{
		f := func() (v complex64) { return 'a' + 1i }
		x := any(f())
		show("complex64 #136", x)
		_, ok := x.(complex64)
		fmt.Println(ok)
	}
	{
		a, b := pair(func() (float64, string) { return kUn / 2, "z" })
		show("float64 #133", a)
		show("float64 #133", b)
	}
	{
		f := func(n int) float64 {
			switch n {
			case 0:
				return 7 % 4
			case 1:
				var z float64 = 1.5 + 1
				return z
			}
			return 1.5 + 1
		}
		for i := range 3 {
			show("float64 #135", f(i))
		}
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() int8 { return 0b11 + 1 }() }()
		show("int8 #14", <-c)
	}
	{
		f := func(n int) Tiny {
			switch n {
			case 0:
				return 0x1F
			case 1:
				var z Tiny = ^3
				return z
			}
			return ^3
		}
		for i := range 3 {
			show("Tiny #169", f(i))
		}
	}
	{
		var f = func() complex128 { return -1i }
		g := f
		show("complex128 #149", g())
		fmt.Printf("%T\n", g)
	}
	{
		a, b := pair(func() (uint16, string) { return 10 - 3.0, "z" })
		show("uint16 #72", a)
		show("uint16 #72", b)
	}
	{
		f := func() (v float64) { return 1.5 + 1 }
		x := any(f())
		show("float64 #129", x)
		_, ok := x.(float64)
		fmt.Println(ok)
	}
	{
		f := func(b bool) int16 {
			if b {
				return 7 / 2
			}
			return ^3
		}
		show("int16 #21", f(true))
		show("int16 #21", f(false))
	}
	{
		fs := []func() Tiny{func() Tiny { return 2 ^ 7 }, func() Tiny { return 2 ^ 7 }}
		for _, f := range fs {
			show("Tiny #168", f())
		}
	}
}

func part13() {
	{
		fs := []func() int{func() int { return 0b11 + 1 }, func() int { return -kUn }}
		for _, f := range fs {
			show("int #2", f())
		}
	}
	{
		f := func() int16 { return 10 - 3.0 }
		show("int16 #27", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int16(10 - 3.0)])
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint { return (4) }() }()
		show("uint #49", <-c)
	}
	{
		h := holder[complex64]{f: func() complex64 { return (1 + 1i) * 2 }}
		show("complex64 #141", h.f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint8 { return 7 / 2 }() }()
		show("uint8 #60", <-c)
	}
	{
		f := func(b bool) uint8 {
			if b {
				return 3 * (2 + 1)
			}
			return 9 & 12
		}
		show("uint8 #63", f(true))
		show("uint8 #63", f(false))
	}
	{
		f := func() func() int8 { return func() int8 { return kFl * 2 } }
		show("int8 #18", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() func() string { return func() string { return kSt } }
		show("string #153", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func(n int) int32 {
			switch n {
			case 0:
				return 1e2
			case 1:
				var z int32 = 2 ^ 7
				return z
			}
			return 2 ^ 7
		}
		for i := range 3 {
			show("int32 #29", f(i))
		}
	}
	{
		f := func() (v Ch) { return 0b11 + 1 }
		x := any(f())
		show("Ch #219", x)
		_, ok := x.(Ch)
		fmt.Println(ok)
	}
	{
		show("int8 #17", func() int8 { return 1 << 3 }())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() byte { return 8 >> 1 }() }()
		show("byte #104", <-c)
	}
}

func part14() {
	{
		show("uint8 #57", call(func() uint8 { return ^0 + 9 }))
	}
	{
		show("complex128 #145", func() complex128 { return 'a' + 1i }())
	}
	{
		fs := []func() uint16{func() uint16 { return 3 * (2 + 1) }, func() uint16 { return 2 ^ 7 }}
		for _, f := range fs {
			show("uint16 #64", f())
		}
	}
	{
		f := func() func() int8 { return func() int8 { return (4) } }
		show("int8 #11", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() int { return -1 - 2 }
		show("int #6", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int(-1 - 2)])
	}
	{
		show("uint32 #76", call(func() uint32 { return ^0 + 9 }))
	}
	{
		show("Wide #183", func() Wide { return 9 & 12 }())
	}
	{
		f := func() (v Ratio) { return 2 * 3 / 4.0 }
		x := any(f())
		show("Ratio #197", x)
		_, ok := x.(Ratio)
		fmt.Println(ok)
	}
	{
		show("Ch #225", call(func() Ch { return 6 | 1 }))
	}
	{
		a, b := pair(func() (string, string) { return "", "z" })
		show("string #152", a)
		show("string #152", b)
	}
	{
		show("int #5", call(func() int { return 1 + 2 }))
	}
	{
		f := func() (v Half) { return (0.25) }
		x := any(f())
		show("Half #203", x)
		_, ok := x.(Half)
		fmt.Println(ok)
	}
}

func part15() {
	{
		show("Cnt #158", func() Cnt { return 0o17 }())
	}
	{
		f := func(n int) int64 {
			switch n {
			case 0:
				return 6 | 1
			case 1:
				var z int64 = -kUn
				return z
			}
			return -kUn
		}
		for i := range 3 {
			show("int64 #42", f(i))
		}
	}
	{
		f := func(b bool) uint {
			if b {
				return 9 & 12
			}
			return +5
		}
		show("uint #47", f(true))
		show("uint #47", f(false))
	}
	{
		f := func() func() uint8 { return func() uint8 { return 0x1F } }
		show("uint8 #62", f()())
		fmt.Printf("%T\n", f())
	}
	{
		a, b := pair(func() (byte, string) { return 9 & 12, "z" })
		show("byte #108", a)
		show("byte #108", b)
	}
	{
		f := func(b bool) rune {
			if b {
				return 1 + 2
			}
			return 2 ^ 7
		}
		show("rune #110", f(true))
		show("rune #110", f(false))
	}
	{
		show("Cx #216", func() Cx { return 'a' + 1i }())
	}
	{
		show("Cnt #157", func() Cnt { return -kUn }())
	}
	{
		show("float64 #130", func() float64 { return kFl }())
	}
	{
		f := func(b bool) complex64 {
			if b {
				return 1 + 2i
			}
			return -1i
		}
		show("complex64 #139", f(true))
		show("complex64 #139", f(false))
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Wide { return 2 ^ 7 }() }()
		show("Wide #177", <-c)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() int16 { return 7 % 4 }() }()
		show("int16 #20", <-c)
	}
}

func part16() {
	{
		c := make(chan any, 2)
		go func() { c <- func() Text { return ("x") }() }()
		show("Text #230", <-c)
	}
	{
		f := func() Ch { return 1 << 3 }
		show("Ch #227", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Ch(1 << 3)])
	}
	{
		fs := []func() Dur{func() Dur { return 'a' + 1 - 'a' }, func() Dur { return kUn }}
		for _, f := range fs {
			show("Dur #184", f())
		}
	}
	{
		a, b := pair(func() (complex64, string) { return 1 / 2.0, "z" })
		show("complex64 #137", a)
		show("complex64 #137", b)
	}
	{
		show("Tiny #173", func() Tiny { return 7 % 4 }())
	}
	{
		h := holder[Cx]{f: func() Cx { return -1i }}
		show("Cx #215", h.f())
	}
	{
		var f = func() int { return 5 &^ 1 }
		g := f
		show("int #3", g())
		fmt.Printf("%T\n", g)
	}
	{
		var f = func() Cx { return 3 }
		g := f
		show("Cx #212", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func() (v rune) { return 7 % 4 }
		x := any(f())
		show("rune #112", x)
		_, ok := x.(rune)
		fmt.Println(ok)
	}
	{
		f := func() Ch { return kUn }
		show("Ch #223", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Ch(kUn)])
	}
	{
		var f = func() int8 { return 6 / 2.0 }
		g := f
		show("int8 #12", g())
		fmt.Printf("%T\n", g)
	}
	{
		a, b := pair(func() (int, string) { return 1 << 3, "z" })
		show("int #7", a)
		show("int #7", b)
	}
}

func part17() {
	{
		f := func(b bool) int64 {
			if b {
				return ^0 + 9
			}
			return 'a' + 1 - 'a'
		}
		show("int64 #39", f(true))
		show("int64 #39", f(false))
	}
	{
		f := func(b bool) string {
			if b {
				return ("x")
			}
			return "a" + "b"
		}
		show("string #154", f(true))
		show("string #154", f(false))
	}
	{
		fs := []func() Text{func() Text { return kSt }, func() Text { return kSt + "!" }}
		for _, f := range fs {
			show("Text #231", f())
		}
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint32 { return 'a' + 1 - 'a' }() }()
		show("uint32 #73", <-c)
	}
	{
		show("float32 #123", func() float32 { return 1e-3 }())
	}
	{
		f := func(n int) Half {
			switch n {
			case 0:
				return kUn / 2
			case 1:
				var z Half = 10 / 4 * 2.5
				return z
			}
			return 10 / 4 * 2.5
		}
		for i := range 3 {
			show("Half #207", f(i))
		}
	}
	{
		f := func() (v uint16) { return 2 ^ 7 }
		x := any(f())
		show("uint16 #71", x)
		_, ok := x.(uint16)
		fmt.Println(ok)
	}
	{
		f := func() (v Cnt) { return 2.0 }
		x := any(f())
		show("Cnt #163", x)
		_, ok := x.(Cnt)
		fmt.Println(ok)
	}
	{
		h := holder[Half]{f: func() Half { return 1.5 + 1 }}
		show("Half #204", h.f())
	}
	{
		f := func() (v uintptr) { return 9 & 12 }
		x := any(f())
		show("uintptr #94", x)
		_, ok := x.(uintptr)
		fmt.Println(ok)
	}
	{
		f := func(n int) uint64 {
			switch n {
			case 0:
				return kFl * 2
			case 1:
				var z uint64 = 0b11 + 1
				return z
			}
			return 0b11 + 1
		}
		for i := range 3 {
			show("uint64 #90", f(i))
		}
	}
	{
		show("Ratio #201", call(func() Ratio { return 10 / 4 * 2.5 }))
	}
}

func part18() {
	{
		f := func(n int) Ch {
			switch n {
			case 0:
				return 9 & 12
			case 1:
				var z Ch = 0o17
				return z
			}
			return 0o17
		}
		for i := range 3 {
			show("Ch #220", f(i))
		}
	}
	{
		f := func() func() int32 { return func() int32 { return -(3) } }
		show("int32 #28", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() func() uintptr { return func() uintptr { return 1e2 } }
		show("uintptr #93", f()())
		fmt.Printf("%T\n", f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() string { return "a" + "b" }() }()
		show("string #156", <-c)
	}
	{
		f := func() int16 { return -7 % 4 }
		show("int16 #25", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int16(-7 % 4)])
	}
	{
		f := func(n int) Wide {
			switch n {
			case 0:
				return 1 + 2
			case 1:
				var z Wide = 1 << 3
				return z
			}
			return 1 << 3
		}
		for i := range 3 {
			show("Wide #176", f(i))
		}
	}
	{
		a, b := pair(func() (uint64, string) { return 2 ^ 7, "z" })
		show("uint64 #88", a)
		show("uint64 #88", b)
	}
	{
		f := func() (v Ratio) { return 1 / 2 }
		x := any(f())
		show("Ratio #196", x)
		_, ok := x.(Ratio)
		fmt.Println(ok)
	}
	{
		var f = func() uintptr { return kUn + 1 }
		g := f
		show("uintptr #91", g())
		fmt.Printf("%T\n", g)
	}
	{
		h := holder[complex64]{f: func() complex64 { return -1i }}
		show("complex64 #143", h.f())
	}
	{
		f := func() (v int8) { return 7 / 2 }
		x := any(f())
		show("int8 #13", x)
		_, ok := x.(int8)
		fmt.Println(ok)
	}
	{
		show("float32 #122", func() float32 { return -0.0 }())
	}
}

func part19() {
	{
		f := func(n int) uint16 {
			switch n {
			case 0:
				return kUn
			case 1:
				var z uint16 = 0o17
				return z
			}
			return 0o17
		}
		for i := range 3 {
			show("uint16 #69", f(i))
		}
	}
	{
		var f = func() Tiny { return 2.0 }
		g := f
		show("Tiny #170", g())
		fmt.Printf("%T\n", g)
	}
	{
		fs := []func() float64{func() float64 { return 1 / 2 }, func() float64 { return 1 / 2.0 }}
		for _, f := range fs {
			show("float64 #131", f())
		}
	}
	{
		h := holder[uint32]{f: func() uint32 { return 1e2 }}
		show("uint32 #80", h.f())
	}
}

func main() {
	part0()
	part1()
	part2()
	part3()
	part4()
	part5()
	part6()
	part7()
	part8()
	part9()
	part10()
	part11()
	part12()
	part13()
	part14()
	part15()
	part16()
	part17()
	part18()
	part19()
}
