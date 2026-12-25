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
		f := func() uint32 { return 8 >> 1 }
		show("uint32 #80", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint32(8 >> 1)])
	}
	{
		a, b := pair(func() (uintptr, string) { return 0o17, "z" })
		show("uintptr #97", a)
		show("uintptr #97", b)
	}
	{
		h := holder[Ch]{f: func() Ch { return +5 }}
		show("Ch #226", h.f())
	}
	{
		f := func(n int) Text {
			switch n {
			case 0:
				return kSt + "!"
			case 1:
				var z Text = kSt + "!"
				return z
			}
			return kSt + "!"
		}
		for i := range 3 {
			show("Text #228", f(i))
		}
	}
	{
		f := func() (v int64) { return ^0 + 9 }
		x := any(f())
		show("int64 #44", x)
		_, ok := x.(int64)
		fmt.Println(ok)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint32 { return 9 & 12 }() }()
		show("uint32 #78", <-c)
	}
	{
		show("int64 #42", call(func() int64 { return +5 }))
	}
	{
		f := func(b bool) complex64 {
			if b {
				return 3
			}
			return -1i
		}
		show("complex64 #141", f(true))
		show("complex64 #141", f(false))
	}
	{
		show("complex64 #139", func() complex64 { return (1 + 1i) * 2 }())
	}
	{
		a, b := pair(func() (Cx, string) { return 1 / 2.0, "z" })
		show("Cx #218", a)
		show("Cx #218", b)
	}
	{
		f := func(n int) int16 {
			switch n {
			case 0:
				return 0x1F
			case 1:
				var z int16 = -1 - 2
				return z
			}
			return -1 - 2
		}
		for i := range 3 {
			show("int16 #22", f(i))
		}
	}
	{
		f := func() (v int) { return 'a' + 1 - 'a' }
		x := any(f())
		show("int #7", x)
		_, ok := x.(int)
		fmt.Println(ok)
	}
}

func part1() {
	{
		f := func() func() Wide { return func() Wide { return kUn } }
		show("Wide #177", f()())
		fmt.Printf("%T\n", f())
	}
	{
		h := holder[complex64]{f: func() complex64 { return kFl }}
		show("complex64 #136", h.f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint64 { return 6 / 2.0 }() }()
		show("uint64 #86", <-c)
	}
	{
		show("float64 #128", call(func() float64 { return 1 << 2 }))
	}
	{
		f := func(b bool) uint8 {
			if b {
				return ^0 + 9
			}
			return +5
		}
		show("uint8 #60", f(true))
		show("uint8 #60", f(false))
	}
	{
		f := func() (v complex64) { return 1 + 2i }
		x := any(f())
		show("complex64 #140", x)
		_, ok := x.(complex64)
		fmt.Println(ok)
	}
	{
		f := func(n int) Tiny {
			switch n {
			case 0:
				return 7 % 4
			case 1:
				var z Tiny = 2 ^ 7
				return z
			}
			return 2 ^ 7
		}
		for i := range 3 {
			show("Tiny #169", f(i))
		}
	}
	{
		h := holder[float32]{f: func() float32 { return 1 / 2.0 }}
		show("float32 #125", h.f())
	}
	{
		f := func() (v float32) { return kUn / 2 }
		x := any(f())
		show("float32 #120", x)
		_, ok := x.(float32)
		fmt.Println(ok)
	}
	{
		f := func(n int) int8 {
			switch n {
			case 0:
				return ^3
			case 1:
				var z int8 = 5 &^ 1
				return z
			}
			return 5 &^ 1
		}
		for i := range 3 {
			show("int8 #14", f(i))
		}
	}
	{
		f := func(n int) int {
			switch n {
			case 0:
				return 0o17
			case 1:
				var z int = kUn
				return z
			}
			return kUn
		}
		for i := range 3 {
			show("int #5", f(i))
		}
	}
	{
		f := func() func() Dur { return func() Dur { return 7 % 4 } }
		show("Dur #192", f()())
		fmt.Printf("%T\n", f())
	}
}

func part2() {
	{
		f := func() func() uint16 { return func() uint16 { return kUn } }
		show("uint16 #71", f()())
		fmt.Printf("%T\n", f())
	}
	{
		show("int #4", call(func() int { return 1e2 }))
	}
	{
		f := func(n int) Ratio {
			switch n {
			case 0:
				return (0.25)
			case 1:
				var z Ratio = 'a'
				return z
			}
			return 'a'
		}
		for i := range 3 {
			show("Ratio #196", f(i))
		}
	}
	{
		fs := []func() Cnt{func() Cnt { return 1 << 3 }, func() Cnt { return -(3) }}
		for _, f := range fs {
			show("Cnt #162", f())
		}
	}
	{
		fs := []func() Cnt{func() Cnt { return (4) }, func() Cnt { return 1 + 2 }}
		for _, f := range fs {
			show("Cnt #159", f())
		}
	}
	{
		f := func() func() uint { return func() uint { return 8 >> 1 } }
		show("uint #54", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() (v Ch) { return 2.0 }
		x := any(f())
		show("Ch #223", x)
		_, ok := x.(Ch)
		fmt.Println(ok)
	}
	{
		f := func() func() float64 { return func() float64 { return 2 * 3 / 4.0 } }
		show("float64 #127", f()())
		fmt.Printf("%T\n", f())
	}
	{
		var f = func() int64 { return ^3 }
		g := f
		show("int64 #45", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func(n int) Dur {
			switch n {
			case 0:
				return kUn
			case 1:
				var z Dur = kFl * 2
				return z
			}
			return kFl * 2
		}
		for i := range 3 {
			show("Dur #190", f(i))
		}
	}
	{
		h := holder[int32]{f: func() int32 { return 'a' + 1 - 'a' }}
		show("int32 #30", h.f())
	}
	{
		f := func(b bool) Half {
			if b {
				return -(3)
			}
			return 10 / 4 * 2.5
		}
		show("Half #210", f(true))
		show("Half #210", f(false))
	}
}

func part3() {
	{
		show("Dur #188", call(func() Dur { return 7 / 2 }))
	}
	{
		a, b := pair(func() (uint, string) { return 3 * (2 + 1), "z" })
		show("uint #51", a)
		show("uint #51", b)
	}
	{
		a, b := pair(func() (Ratio, string) { return kFl / 3, "z" })
		show("Ratio #197", a)
		show("Ratio #197", b)
	}
	{
		a, b := pair(func() (Tiny, string) { return 6 / 2.0, "z" })
		show("Tiny #173", a)
		show("Tiny #173", b)
	}
	{
		fs := []func() float32{func() float32 { return 2 * 3 / 4.0 }, func() float32 { return -(3) }}
		for _, f := range fs {
			show("float32 #118", f())
		}
	}
	{
		var f = func() int16 { return 5 &^ 1 }
		g := f
		show("int16 #19", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func(b bool) uintptr {
			if b {
				return 8 >> 1
			}
			return 1 << 3
		}
		show("uintptr #92", f(true))
		show("uintptr #92", f(false))
	}
	{
		f := func() Ch { return -(3) }
		show("Ch #219", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Ch(-(3))])
	}
	{
		var f = func() int16 { return 7 / 2 }
		g := f
		show("int16 #24", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func() func() Tiny { return func() Tiny { return 0o17 } }
		show("Tiny #170", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func(b bool) complex128 {
			if b {
				return (1 + 1i) * 2
			}
			return 'a' + 1i
		}
		show("complex128 #145", f(true))
		show("complex128 #145", f(false))
	}
	{
		h := holder[Cx]{f: func() Cx { return kFl }}
		show("Cx #213", h.f())
	}
}

func part4() {
	{
		f := func(b bool) rune {
			if b {
				return 2.0
			}
			return -kUn
		}
		show("rune #114", f(true))
		show("rune #114", f(false))
	}
	{
		f := func() func() Cx { return func() Cx { return 2i } }
		show("Cx #217", f()())
		fmt.Printf("%T\n", f())
	}
	{
		fs := []func() uint32{func() uint32 { return 'a' + 1 - 'a' }, func() uint32 { return kUn }}
		for _, f := range fs {
			show("uint32 #73", f())
		}
	}
	{
		show("uint16 #68", call(func() uint16 { return 6 | 1 }))
	}
	{
		show("Ratio #193", call(func() Ratio { return kUn / 2 }))
	}
	{
		fs := []func() int8{func() int8 { return 0o17 }, func() int8 { return 0o17 }}
		for _, f := range fs {
			show("int8 #11", f())
		}
	}
	{
		fs := []func() uint{func() uint { return +5 }, func() uint { return (4) }}
		for _, f := range fs {
			show("uint #50", f())
		}
	}
	{
		var f = func() int32 { return 0x1F }
		g := f
		show("int32 #36", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func() uint8 { return 2 ^ 7 }
		show("uint8 #61", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint8(2 ^ 7)])
	}
	{
		f := func() func() complex64 { return func() complex64 { return -1i } }
		show("complex64 #142", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func(n int) Ch {
			switch n {
			case 0:
				return 8 >> 1
			case 1:
				var z Ch = -(3)
				return z
			}
			return -(3)
		}
		for i := range 3 {
			show("Ch #222", f(i))
		}
	}
	{
		f := func(n int) Tiny {
			switch n {
			case 0:
				return -7 % 4
			case 1:
				var z Tiny = 8 >> 1
				return z
			}
			return 8 >> 1
		}
		for i := range 3 {
			show("Tiny #166", f(i))
		}
	}
}

func part5() {
	{
		a, b := pair(func() (int, string) { return +5, "z" })
		show("int #9", a)
		show("int #9", b)
	}
	{
		f := func(n int) int16 {
			switch n {
			case 0:
				return 9 & 12
			case 1:
				var z int16 = 9 & 12
				return z
			}
			return 9 & 12
		}
		for i := range 3 {
			show("int16 #20", f(i))
		}
	}
	{
		f := func(n int) float32 {
			switch n {
			case 0:
				return 7 % 4
			case 1:
				var z float32 = 0x1p-2
				return z
			}
			return 0x1p-2
		}
		for i := range 3 {
			show("float32 #121", f(i))
		}
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() int64 { return 8 >> 1 }() }()
		show("int64 #40", <-c)
	}
	{
		a, b := pair(func() (uint64, string) { return 3 * (2 + 1), "z" })
		show("uint64 #90", a)
		show("uint64 #90", b)
	}
	{
		show("uintptr #96", func() uintptr { return 10 - 3.0 }())
	}
	{
		f := func() rune { return 2 ^ 7 }
		show("rune #113", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[rune(2 ^ 7)])
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Half { return 1 << 2 }() }()
		show("Half #204", <-c)
	}
	{
		fs := []func() float32{func() float32 { return 'a' }, func() float32 { return 1e-3 }}
		for _, f := range fs {
			show("float32 #122", f())
		}
	}
	{
		h := holder[uint32]{f: func() uint32 { return +5 }}
		show("uint32 #74", h.f())
	}
	{
		a, b := pair(func() (int8, string) { return 7 / 2, "z" })
		show("int8 #16", a)
		show("int8 #16", b)
	}
	{
		var f = func() uintptr { return 1 << 3 }
		g := f
		show("uintptr #99", g())
		fmt.Printf("%T\n", g)
	}
}

func part6() {
	{
		f := func() func() Cx { return func() Cx { return (1 + 1i) * 2 } }
		show("Cx #215", f()())
		fmt.Printf("%T\n", f())
	}
	{
		show("Wide #176", call(func() Wide { return 0o17 }))
	}
	{
		f := func(b bool) Cnt {
			if b {
				return ^0 + 9
			}
			return -(3)
		}
		show("Cnt #165", f(true))
		show("Cnt #165", f(false))
	}
	{
		f := func() int { return -7 / 2 }
		show("int #1", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int(-7 / 2)])
	}
	{
		var f = func() uint8 { return (4) }
		g := f
		show("uint8 #59", g())
		fmt.Printf("%T\n", g)
	}
	{
		show("uint #46", call(func() uint { return 6 / 2.0 }))
	}
	{
		var f = func() int { return (4) }
		g := f
		show("int #6", g())
		fmt.Printf("%T\n", g)
	}
	{
		show("byte #103", func() byte { return +5 }())
	}
	{
		a, b := pair(func() (Wide, string) { return 1 + 2, "z" })
		show("Wide #175", a)
		show("Wide #175", b)
	}
	{
		var f = func() Half { return 7 % 4 }
		g := f
		show("Half #206", g())
		fmt.Printf("%T\n", g)
	}
	{
		var f = func() string { return ("x") }
		g := f
		show("string #154", g())
		fmt.Printf("%T\n", g)
	}
	{
		h := holder[Cnt]{f: func() Cnt { return 7 / 2 }}
		show("Cnt #163", h.f())
	}
}

func part7() {
	{
		f := func(b bool) Half {
			if b {
				return 1e-3
			}
			return 7 % 4
		}
		show("Half #203", f(true))
		show("Half #203", f(false))
	}
	{
		a, b := pair(func() (complex128, string) { return 1 + 2i, "z" })
		show("complex128 #151", a)
		show("complex128 #151", b)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() rune { return (4) }() }()
		show("rune #112", <-c)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Cnt { return +5 }() }()
		show("Cnt #157", <-c)
	}
	{
		var f = func() uint { return 9 & 12 }
		g := f
		show("uint #49", g())
		fmt.Printf("%T\n", g)
	}
	{
		show("float64 #133", call(func() float64 { return kFl / 3 }))
	}
	{
		var f = func() int { return 8 >> 1 }
		g := f
		show("int #2", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func() func() Dur { return func() Dur { return 1 + 2 } }
		show("Dur #187", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func(n int) Ch {
			switch n {
			case 0:
				return kUn + 1
			case 1:
				var z Ch = 1 + 2
				return z
			}
			return 1 + 2
		}
		for i := range 3 {
			show("Ch #224", f(i))
		}
	}
	{
		show("Ratio #195", call(func() Ratio { return -(3) }))
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Cnt { return 7 % 4 }() }()
		show("Cnt #158", <-c)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() string { return "a" + "b" }() }()
		show("string #152", <-c)
	}
}

func part8() {
	{
		show("uint8 #62", func() uint8 { return 'a' + 1 - 'a' }())
	}
	{
		f := func() func() Ratio { return func() Ratio { return 7 % 4 } }
		show("Ratio #198", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func(b bool) Wide {
			if b {
				return kFl * 2
			}
			return 6 / 2.0
		}
		show("Wide #183", f(true))
		show("Wide #183", f(false))
	}
	{
		f := func() (v uint) { return 'a' + 1 - 'a' }
		x := any(f())
		show("uint #47", x)
		_, ok := x.(uint)
		fmt.Println(ok)
	}
	{
		fs := []func() string{func() string { return "" }, func() string { return kSt + "!" }}
		for _, f := range fs {
			show("string #153", f())
		}
	}
	{
		var f = func() uint8 { return kUn + 1 }
		g := f
		show("uint8 #58", g())
		fmt.Printf("%T\n", g)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint8 { return 3 * (2 + 1) }() }()
		show("uint8 #55", <-c)
	}
	{
		h := holder[int32]{f: func() int32 { return -(3) }}
		show("int32 #31", h.f())
	}
	{
		a, b := pair(func() (uint16, string) { return 0b11 + 1, "z" })
		show("uint16 #64", a)
		show("uint16 #64", b)
	}
	{
		f := func() Dur { return -kUn }
		show("Dur #186", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Dur(-kUn)])
	}
	{
		fs := []func() Wide{func() Wide { return +5 }, func() Wide { return 1e2 }}
		for _, f := range fs {
			show("Wide #181", f())
		}
	}
	{
		f := func() Half { return 1 / 2 }
		show("Half #208", f())
		m := map[any]int{f(): 1}
		fmt.Println(len(m))
	}
}

func part9() {
	{
		f := func() int64 { return 7 / 2 }
		show("int64 #37", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int64(7 / 2)])
	}
	{
		fs := []func() Ch{func() Ch { return ^0 + 9 }, func() Ch { return 1 << 3 }}
		for _, f := range fs {
			show("Ch #221", f())
		}
	}
	{
		a, b := pair(func() (Dur, string) { return 2.0, "z" })
		show("Dur #184", a)
		show("Dur #184", b)
	}
	{
		h := holder[string]{f: func() string { return kSt + "!" }}
		show("string #155", h.f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Ch { return 10 - 3.0 }() }()
		show("Ch #220", <-c)
	}
	{
		f := func() func() complex128 { return func() complex128 { return 'a' + 1i } }
		show("complex128 #146", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() (v uint32) { return 1 << 3 }
		x := any(f())
		show("uint32 #76", x)
		_, ok := x.(uint32)
		fmt.Println(ok)
	}
	{
		f := func() Wide { return 6 / 2.0 }
		show("Wide #179", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Wide(6 / 2.0)])
	}
	{
		fs := []func() uint8{func() uint8 { return 5 &^ 1 }, func() uint8 { return 7 % 4 }}
		for _, f := range fs {
			show("uint8 #56", f())
		}
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() rune { return 6 / 2.0 }() }()
		show("rune #111", <-c)
	}
	{
		fs := []func() uint16{func() uint16 { return kFl * 2 }, func() uint16 { return 6 | 1 }}
		for _, f := range fs {
			show("uint16 #66", f())
		}
	}
	{
		show("int16 #23", func() int16 { return +5 }())
	}
}

func part10() {
	{
		a, b := pair(func() (byte, string) { return 7 % 4, "z" })
		show("byte #108", a)
		show("byte #108", b)
	}
	{
		a, b := pair(func() (uint64, string) { return 1 + 2, "z" })
		show("uint64 #83", a)
		show("uint64 #83", b)
	}
	{
		fs := []func() float64{func() float64 { return -(3) }, func() float64 { return 10 / 4 * 2.5 }}
		for _, f := range fs {
			show("float64 #132", f())
		}
	}
	{
		f := func(b bool) Text {
			if b {
				return "a" + "b"
			}
			return kSt
		}
		show("Text #232", f(true))
		show("Text #232", f(false))
	}
	{
		fs := []func() byte{func() byte { return 8 >> 1 }, func() byte { return 1 + 2 }}
		for _, f := range fs {
			show("byte #102", f())
		}
	}
	{
		show("int8 #10", call(func() int8 { return (4) }))
	}
	{
		f := func(n int) rune {
			switch n {
			case 0:
				return -1 - 2
			case 1:
				var z rune = 9 & 12
				return z
			}
			return 9 & 12
		}
		for i := range 3 {
			show("rune #110", f(i))
		}
	}
	{
		show("Cnt #164", func() Cnt { return 2 ^ 7 }())
	}
	{
		show("Tiny #171", call(func() Tiny { return 2 ^ 7 }))
	}
	{
		f := func() func() uint16 { return func() uint16 { return kUn + 1 } }
		show("uint16 #67", f()())
		fmt.Printf("%T\n", f())
	}
	{
		a, b := pair(func() (Ch, string) { return (4), "z" })
		show("Ch #227", a)
		show("Ch #227", b)
	}
	{
		f := func() int32 { return +5 }
		show("int32 #28", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int32(+5)])
	}
}

func part11() {
	{
		f := func(b bool) uint16 {
			if b {
				return 1 + 2
			}
			return 6 | 1
		}
		show("uint16 #69", f(true))
		show("uint16 #69", f(false))
	}
	{
		f := func() (v int16) { return 6 / 2.0 }
		x := any(f())
		show("int16 #26", x)
		_, ok := x.(int16)
		fmt.Println(ok)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Cnt { return 10 - 3.0 }() }()
		show("Cnt #160", <-c)
	}
	{
		f := func() func() byte { return func() byte { return 10 - 3.0 } }
		show("byte #106", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func(n int) uint {
			switch n {
			case 0:
				return 0o17
			case 1:
				var z uint = 'a' + 1 - 'a'
				return z
			}
			return 'a' + 1 - 'a'
		}
		for i := range 3 {
			show("uint #48", f(i))
		}
	}
	{
		f := func() int32 { return 0b11 + 1 }
		show("int32 #29", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[int32(0b11 + 1)])
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Cnt { return 5 &^ 1 }() }()
		show("Cnt #161", <-c)
	}
	{
		a, b := pair(func() (uint8, string) { return +5, "z" })
		show("uint8 #57", a)
		show("uint8 #57", b)
	}
	{
		f := func(n int) string {
			switch n {
			case 0:
				return kSt
			case 1:
				var z string = kSt
				return z
			}
			return kSt
		}
		for i := range 3 {
			show("string #156", f(i))
		}
	}
	{
		show("int64 #38", func() int64 { return 0o17 }())
	}
	{
		var f = func() Half { return kUn / 2 }
		g := f
		show("Half #207", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func(n int) int64 {
			switch n {
			case 0:
				return -7 % 4
			case 1:
				var z int64 = 2 ^ 7
				return z
			}
			return 2 ^ 7
		}
		for i := range 3 {
			show("int64 #43", f(i))
		}
	}
}

func part12() {
	{
		f := func(b bool) float64 {
			if b {
				return 1e-3
			}
			return 3 / 2
		}
		show("float64 #130", f(true))
		show("float64 #130", f(false))
	}
	{
		f := func() Dur { return 10 - 3.0 }
		show("Dur #189", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Dur(10 - 3.0)])
	}
	{
		show("uint64 #88", call(func() uint64 { return 'a' + 1 - 'a' }))
	}
	{
		f := func() func() float32 { return func() float32 { return -0.0 } }
		show("float32 #119", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func() uint32 { return ^0 + 9 }
		show("uint32 #79", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[uint32(^0 + 9)])
	}
	{
		f := func() (v byte) { return ^0 + 9 }
		x := any(f())
		show("byte #104", x)
		_, ok := x.(byte)
		fmt.Println(ok)
	}
	{
		h := holder[Half]{f: func() Half { return 2 * 3 / 4.0 }}
		show("Half #202", h.f())
	}
	{
		a, b := pair(func() (uintptr, string) { return 0x1F, "z" })
		show("uintptr #93", a)
		show("uintptr #93", b)
	}
	{
		h := holder[Ch]{f: func() Ch { return 1 << 3 }}
		show("Ch #225", h.f())
	}
	{
		show("Tiny #172", call(func() Tiny { return -1 - 2 }))
	}
	{
		h := holder[Text]{f: func() Text { return kSt }}
		show("Text #230", h.f())
	}
	{
		f := func() func() uint16 { return func() uint16 { return 10 - 3.0 } }
		show("uint16 #65", f()())
		fmt.Printf("%T\n", f())
	}
}

func part13() {
	{
		f := func() (v Ratio) { return 2 * 3 / 4.0 }
		x := any(f())
		show("Ratio #194", x)
		_, ok := x.(Ratio)
		fmt.Println(ok)
	}
	{
		h := holder[float32]{f: func() float32 { return -(3) }}
		show("float32 #126", h.f())
	}
	{
		show("Wide #178", call(func() Wide { return 6 | 1 }))
	}
	{
		a, b := pair(func() (int8, string) { return 6 | 1, "z" })
		show("int8 #13", a)
		show("int8 #13", b)
	}
	{
		show("int32 #35", func() int32 { return (4) }())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() int8 { return -7 % 4 }() }()
		show("int8 #15", <-c)
	}
	{
		fs := []func() Cx{func() Cx { return 3 }, func() Cx { return 1 / 2.0 }}
		for _, f := range fs {
			show("Cx #211", f())
		}
	}
	{
		fs := []func() int16{func() int16 { return 2 ^ 7 }, func() int16 { return 1 + 2 }}
		for _, f := range fs {
			show("int16 #21", f())
		}
	}
	{
		f := func(b bool) uintptr {
			if b {
				return 2 ^ 7
			}
			return 2.0
		}
		show("uintptr #98", f(true))
		show("uintptr #98", f(false))
	}
	{
		var f = func() uintptr { return 3 * (2 + 1) }
		g := f
		show("uintptr #94", g())
		fmt.Printf("%T\n", g)
	}
	{
		var f = func() rune { return 7 % 4 }
		g := f
		show("rune #117", g())
		fmt.Printf("%T\n", g)
	}
	{
		show("float32 #123", func() float32 { return 1 / 2 }())
	}
}

func part14() {
	{
		f := func(b bool) uint16 {
			if b {
				return 7 / 2
			}
			return 5 &^ 1
		}
		show("uint16 #72", f(true))
		show("uint16 #72", f(false))
	}
	{
		a, b := pair(func() (rune, string) { return ^0 + 9, "z" })
		show("rune #116", a)
		show("rune #116", b)
	}
	{
		var f = func() int8 { return 8 >> 1 }
		g := f
		show("int8 #18", g())
		fmt.Printf("%T\n", g)
	}
	{
		fs := []func() complex128{func() complex128 { return 1 / 2.0 }, func() complex128 { return 3 }}
		for _, f := range fs {
			show("complex128 #147", f())
		}
	}
	{
		f := func(b bool) Tiny {
			if b {
				return (4)
			}
			return 3 * (2 + 1)
		}
		show("Tiny #174", f(true))
		show("Tiny #174", f(false))
	}
	{
		h := holder[Wide]{f: func() Wide { return 7 % 4 }}
		show("Wide #182", h.f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() Cx { return -1i }() }()
		show("Cx #212", <-c)
	}
	{
		f := func(n int) int64 {
			switch n {
			case 0:
				return kUn
			case 1:
				var z int64 = kUn + 1
				return z
			}
			return kUn + 1
		}
		for i := range 3 {
			show("int64 #39", f(i))
		}
	}
	{
		f := func() func() int32 { return func() int32 { return -7 / 2 } }
		show("int32 #32", f()())
		fmt.Printf("%T\n", f())
	}
	{
		show("Cx #214", call(func() Cx { return 'a' + 1i }))
	}
	{
		fs := []func() int{func() int { return ^0 + 9 }, func() int { return 1 + 2 }}
		for _, f := range fs {
			show("int #3", f())
		}
	}
	{
		a, b := pair(func() (Text, string) { return "", "z" })
		show("Text #229", a)
		show("Text #229", b)
	}
}

func part15() {
	{
		f := func() Ratio { return 1e-3 }
		show("Ratio #200", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Ratio(1e-3)])
	}
	{
		show("Ratio #199", call(func() Ratio { return 10 / 4 * 2.5 }))
	}
	{
		a, b := pair(func() (uint16, string) { return 0o17, "z" })
		show("uint16 #70", a)
		show("uint16 #70", b)
	}
	{
		f := func() (v uintptr) { return ^0 + 9 }
		x := any(f())
		show("uintptr #91", x)
		_, ok := x.(uintptr)
		fmt.Println(ok)
	}
	{
		show("uint64 #82", call(func() uint64 { return kFl * 2 }))
	}
	{
		f := func() Half { return 0x1p-2 }
		show("Half #205", f())
		m := map[any]int{f(): 1}
		fmt.Println(len(m))
	}
	{
		f := func() byte { return kUn }
		show("byte #107", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[byte(kUn)])
	}
	{
		f := func(n int) uint32 {
			switch n {
			case 0:
				return 6 / 2.0
			case 1:
				var z uint32 = 2.0
				return z
			}
			return 2.0
		}
		for i := range 3 {
			show("uint32 #81", f(i))
		}
	}
	{
		f := func() func() complex64 { return func() complex64 { return 2i } }
		show("complex64 #137", f()())
		fmt.Printf("%T\n", f())
	}
	{
		f := func(n int) Tiny {
			switch n {
			case 0:
				return 'a' + 1 - 'a'
			case 1:
				var z Tiny = 'a' + 1 - 'a'
				return z
			}
			return 'a' + 1 - 'a'
		}
		for i := range 3 {
			show("Tiny #167", f(i))
		}
	}
	{
		f := func(b bool) uint32 {
			if b {
				return 0o17
			}
			return 1e2
		}
		show("uint32 #77", f(true))
		show("uint32 #77", f(false))
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() int8 { return kFl * 2 }() }()
		show("int8 #12", <-c)
	}
}

func part16() {
	{
		f := func() (v int8) { return 1 << 3 }
		x := any(f())
		show("int8 #17", x)
		_, ok := x.(int8)
		fmt.Println(ok)
	}
	{
		var f = func() complex128 { return 3 }
		g := f
		show("complex128 #148", g())
		fmt.Printf("%T\n", g)
	}
	{
		a, b := pair(func() (int32, string) { return 1 << 3, "z" })
		show("int32 #33", a)
		show("int32 #33", b)
	}
	{
		h := holder[uint64]{f: func() uint64 { return kUn }}
		show("uint64 #89", h.f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() byte { return 0b11 + 1 }() }()
		show("byte #105", <-c)
	}
	{
		fs := []func() int16{func() int16 { return 1 << 3 }, func() int16 { return 6 / 2.0 }}
		for _, f := range fs {
			show("int16 #25", f())
		}
	}
	{
		h := holder[uint64]{f: func() uint64 { return ^0 + 9 }}
		show("uint64 #84", h.f())
	}
	{
		f := func(b bool) Text {
			if b {
				return ("x")
			}
			return ("x")
		}
		show("Text #231", f(true))
		show("Text #231", f(false))
	}
	{
		f := func() (v byte) { return 'a' + 1 - 'a' }
		x := any(f())
		show("byte #100", x)
		_, ok := x.(byte)
		fmt.Println(ok)
	}
	{
		show("uintptr #95", func() uintptr { return 6 | 1 }())
	}
	{
		show("uint #52", call(func() uint { return kUn + 1 }))
	}
	{
		var f = func() int64 { return 5 &^ 1 }
		g := f
		show("int64 #41", g())
		fmt.Printf("%T\n", g)
	}
}

func part17() {
	{
		f := func(n int) Dur {
			switch n {
			case 0:
				return (4)
			case 1:
				var z Dur = 8 >> 1
				return z
			}
			return 8 >> 1
		}
		for i := range 3 {
			show("Dur #191", f(i))
		}
	}
	{
		h := holder[uint32]{f: func() uint32 { return 0b11 + 1 }}
		show("uint32 #75", h.f())
	}
	{
		var f = func() int { return -kUn }
		g := f
		show("int #8", g())
		fmt.Printf("%T\n", g)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() complex64 { return 'a' + 1i }() }()
		show("complex64 #138", <-c)
	}
	{
		f := func() (v float64) { return 10 / 4 * 2.5 }
		x := any(f())
		show("float64 #134", x)
		_, ok := x.(float64)
		fmt.Println(ok)
	}
	{
		fs := []func() Wide{func() Wide { return 2.0 }, func() Wide { return 9 & 12 }}
		for _, f := range fs {
			show("Wide #180", f())
		}
	}
	{
		f := func() complex128 { return kFl }
		show("complex128 #149", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[complex128(kFl)])
	}
	{
		f := func(b bool) Dur {
			if b {
				return 1e2
			}
			return kFl * 2
		}
		show("Dur #185", f(true))
		show("Dur #185", f(false))
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() complex128 { return 2i }() }()
		show("complex128 #144", <-c)
	}
	{
		f := func() float64 { return 7 % 4 }
		show("float64 #135", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[float64(7 % 4)])
	}
	{
		var f = func() rune { return kUn + 1 }
		g := f
		show("rune #115", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func(b bool) Half {
			if b {
				return 1.5 + 1
			}
			return -(3)
		}
		show("Half #209", f(true))
		show("Half #209", f(false))
	}
}

func part18() {
	{
		fs := []func() Tiny{func() Tiny { return 1e2 }, func() Tiny { return 7 / 2 }}
		for _, f := range fs {
			show("Tiny #168", f())
		}
	}
	{
		f := func(b bool) int32 {
			if b {
				return -7 % 4
			}
			return 2.0
		}
		show("int32 #34", f(true))
		show("int32 #34", f(false))
	}
	{
		a, b := pair(func() (int16, string) { return ^3, "z" })
		show("int16 #27", a)
		show("int16 #27", b)
	}
	{
		var f = func() float32 { return 10 / 4 * 2.5 }
		g := f
		show("float32 #124", g())
		fmt.Printf("%T\n", g)
	}
	{
		f := func() (v complex128) { return -1i }
		x := any(f())
		show("complex128 #150", x)
		_, ok := x.(complex128)
		fmt.Println(ok)
	}
	{
		f := func() (v byte) { return 6 | 1 }
		x := any(f())
		show("byte #101", x)
		_, ok := x.(byte)
		fmt.Println(ok)
	}
	{
		f := func() Ratio { return 1.5 + 1 }
		show("Ratio #201", f())
		m := map[any]int{f(): 1}
		fmt.Println(m[Ratio(1.5 + 1)])
	}
	{
		h := holder[float64]{f: func() float64 { return 1 / 2 }}
		show("float64 #131", h.f())
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint64 { return 8 >> 1 }() }()
		show("uint64 #87", <-c)
	}
	{
		f := func() (v uint64) { return 6 | 1 }
		x := any(f())
		show("uint64 #85", x)
		_, ok := x.(uint64)
		fmt.Println(ok)
	}
	{
		c := make(chan any, 2)
		go func() { c <- func() uint { return 7 / 2 }() }()
		show("uint #53", <-c)
	}
	{
		show("complex64 #143", call(func() complex64 { return 1 / 2.0 }))
	}
}

func part19() {
	{
		fs := []func() float64{func() float64 { return kFl }, func() float64 { return 1e-3 }}
		for _, f := range fs {
			show("float64 #129", f())
		}
	}
	{
		show("uint8 #63", func() uint8 { return 0x1F }())
	}
	{
		a, b := pair(func() (Cx, string) { return 1 + 2i, "z" })
		show("Cx #216", a)
		show("Cx #216", b)
	}
	{
		var f = func() rune { return 8 >> 1 }
		g := f
		show("rune #109", g())
		fmt.Printf("%T\n", g)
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
