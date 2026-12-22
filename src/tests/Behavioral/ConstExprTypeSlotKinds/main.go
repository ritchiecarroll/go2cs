// Every kind of slot that carries a constant's Go type: an interface conversion, assignment, return,
// field, element and key, a type-parameter argument, an interface comparison, a switch tag and its
// cases, a channel send and a variadic interface parameter. Beside them, the typed slots that need
// nothing: a typed destination, an index, a comparison between two typed operands.
package main

import "fmt"

type Name string

type Small uint8

type Sh int16

const bb byte = 200
const nm Name = "nm"
const u8 uint8 = 3
const i8 int8 = -3
const u16 uint16 = 300
const sm Small = 7
const sh Sh = -9

const c8 = u8 + 1
const c9 uint8 = 3 + 4

var pv = u8 + 1
var pa any = u8 + 1

type holder struct {
	v any
	w uint8
}

type Box[T any] struct{ v T }

func gen[T any](v T) string { return fmt.Sprintf("%T %v", v, v) }

func gen2[K comparable, V any](k K, v V) string { return fmt.Sprintf("%T %v %T %v", k, k, v, v) }

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func ret() any { return u8 + 1 }

func ret2() (any, int) { return i8 - 1, 2 }

func vari(tag string, vs ...any) {
	fmt.Print(tag)
	for _, v := range vs {
		fmt.Printf(" %T %v", v, v)
	}
	fmt.Println()
}

func main() {
	n := Name("n")
	show("d1", any(n+"x"))
	show("d2", n+"x")
	show("d3", n+n)
	fmt.Println("d4", gen(n+"y"))
	show("d5", ret())
	r, _ := ret2()
	show("d6", r)
	ch := make(chan any, 1)
	ch <- u16 + 1
	show("d7", <-ch)
	h := holder{v: u8 + 1, w: u8 + 1}
	show("d8", h.v)
	h2 := holder{u8 * 3, u8 * 3}
	show("d9", h2.v)
	var e any = uint8(4)
	fmt.Println("d10", e == u8+1, u8+1 == e, e != u8+1)
	switch e {
	case u8 + 1:
		fmt.Println("d11 uint8 case")
	default:
		fmt.Println("d11 default")
	}
	fmt.Println("d12", gen[uint8](u8+1), gen2(u8+1, i8-1))
	show("d13", c8)
	show("d14", c9)
	show("d15", pv)
	show("d16", pa)
	vari("d17", u8+1, i8-1, u16*2, sm+1, sh-1)
	var lv = u8 + 1
	show("d18", lv)
	bx := Box[any]{v: u8 + 1}
	show("d19", bx.v)
	sl := append([]any{}, u8+1, i8*2)
	fmt.Printf("d20 %T %T\n", sl[0], sl[1])
	fmt.Println("d21", fmt.Sprintf("%T", u8+1), fmt.Sprint(u8+1))
	mm := map[string]any{"k": u8 + 1}
	show("d22", mm["k"])
	mm["j"] = i8 - 1
	show("d23", mm["j"])
	var arr [2]any
	arr[0] = u16 - 1
	show("d24", arr[0])
	f := func() any { return bb - 1 }
	show("d25", f())
	defer show("d26", u8+2)
	show("d27", uint8(255)>>33)
	show("d28", u8<<2>>1)
	show("d29", sh+1)
	show("d30", sh*2)
	show("d31", -sh)
	show("d32", +u8)
	show("d33", ^i8)
	show("d34", -i8)
	show("d35", (u8+1)*2)
	show("d36", u8+1+2)
	show("d37", 1+u8)
	show("d38", uint8(1)<<7)
	show("d39", i8/2)
	show("d40", i8%2)
	show("d41", 1+2)
	show("d42", 1<<3)
	show("d43", 'a'+1)
	show("d44", 1.5+1)
	show("d45", "a"+"b")
	var s8 Small = 9
	show("d46", s8+1)
	show("d47", any(s8<<1))
	var ptr *any = new(any)
	*ptr = u8 + 1
	show("d48", *ptr)
	var ia interface{ String() string }
	_ = ia
	fn := func(v any) { show("d49", v) }
	fn(u8 + 1)
	var fa func(...any) = func(vs ...any) { show("d50", vs[0]) }
	fa(i8 + 1)
	if x, ok := any(u8 + 1).(uint8); ok {
		fmt.Println("d51", x)
	} else {
		fmt.Println("d51 not uint8")
	}
	type pair struct{ a, b any }
	p := pair{u8 + 1, nm + "z"}
	fmt.Printf("d52 %T %T\n", p.a, p.b)
	fmt.Println("d53", gen(bb/2), gen(bb%7), gen(-i8), gen(u8<<1))
	show("d54", min(u8+1, 9))
	show("d55", max(i8-1, -9))
	fmt.Println("d56", gen(min(u8, 9)), gen(max(u8+1, 2)), gen(min(u8+1, u8)), gen(max(i8-1, i8)))
	var vb uint8 = 200
	x5 := max(u8*80, vb)
	show("d57", x5)
	show("d58", min(vb, u8+250, 255))
	show("d59", min(int(u8)+1, 9))
	show("d60", max(u8, 2)+min(u8+1, 1))
	show("d61", any(min(u8+1, 9)))
}
