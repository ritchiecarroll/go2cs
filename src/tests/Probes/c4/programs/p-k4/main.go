package main

import (
	"fmt"
	"strings"
)

var trace []string

func t(s string) int { trace = append(trace, s); return len(trace) - 1 }
func dump(name string) {
	fmt.Println(name, strings.Join(trace, " "))
	trace = nil
}
func try(name string, f func()) {
	defer func() { fmt.Println(name, "=>", recover()) }()
	f()
}

type T struct {
	n    int
	next *T
	m    map[string]int
	a    []int
}

func (x *T) self(s string) *T { t(s); return x }
func (x T) val(s string) T     { t(s); return x }
func pair(s string) (int, int) { t(s); return 1, 2 }
func fail(s string) int        { t(s); panic(s) }

func named() (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("r:%v", r)
			n *= 2
		}
	}()
	n = 5
	return n + 1, fmt.Errorf("x%d", fail("named"))
}
func named2() (n int) {
	defer func() { n += 100 }()
	n = 1
	return n + 1
}
func named3() (a, b int) {
	defer func() { a, b = b, a }()
	return 1, 2
}
func named4() (s []int) {
	defer func() { s = append(s, 9) }()
	s = []int{1}
	return s[:0]
}
func shadow() (err error) {
	defer func() { fmt.Println("deferred sees", err) }()
	if _, err := fmt.Sscan("x", new(int)); err != nil {
		return err
	}
	return nil
}

func main() {
	x := &T{m: map[string]int{}, a: make([]int, 4)}
	x.self("a").a[t("b")] = t("c")
	dump("assign")
	x.self("a").a[t("b")], x.self("c").n = t("d"), t("e")
	dump("tuple")
	x.self("a").a[t("b")] += t("c")
	dump("opassign")
	x.self("a").a[t("b")]++
	dump("inc")
	x.self("a").m[fmt.Sprint(t("b"))] += t("c")
	dump("map op")
	x.self("p").self("q").val("r").val("s")
	dump("chain")
	_ = []int{t("a"), t("b"), t("c")}
	dump("lit")
	_ = map[int]int{t("a"): t("b"), t("c"): t("d")}
	dump("maplit")
	_ = T{n: t("n"), a: []int{t("a")}}
	dump("structlit")
	fmt.Println(t("1") < t("2") && t("3") > t("4") || t("5") == 4)
	dump("logic")
	x.self("a").a[t("b")], x.self("c").a[t("d")] = pair("p")
	dump("tuple call")
	i := 0
	i, x.a[i] = 2, 7
	fmt.Println(i, x.a)
	x.a[0], x.a[1], x.a[2] = x.a[2], x.a[0], x.a[1]
	fmt.Println(x.a)
	head := &T{n: 1}
	head.next = &T{n: 2}
	head, head.next = head.next, head
	fmt.Println(head.n, head.next == nil)
	fmt.Println(named())
	dump("named")
	fmt.Println(named2())
	fmt.Println(named3())
	fmt.Println(named4())
	fmt.Println(shadow())
	try("map nil rhs", func() { var m map[string]int; m["a"] = fail("rhs") })
	try("idx vs rhs", func() { x.a[10] = fail("rhs") })
	try("nil ptr vs rhs", func() { var p *T; p.n = fail("rhs") })
	try("div vs call", func() { z := 0; fmt.Println(1/z, fail("rhs")) })
	try("idx oob read", func() { fmt.Println(x.a[len(x.a)]) })
	try("slice bounds", func() { fmt.Println(x.a[3:1+len(trace)*0]) })
	try("slice bounds2", func() { n := 9; fmt.Println(x.a[:n]) })
	try("slice bounds3", func() { n := 9; fmt.Println(x.a[1:2:n]) })
	try("str idx", func() { n := 9; fmt.Println("abc"[n]) })
	try("str slice", func() { n := 9; a := "abc"; fmt.Println(a[n:]) })
	try("arr conv", func() { fmt.Println([8]int(x.a)) })
	trace = nil
	a, b := 1, 2
	try("partial map", func() { var m map[int]int; a, m[1] = 5, 1 })
	try("partial idx", func() { s := []int{1}; k := 3; b, s[k] = 6, 1 })
	try("partial ptr", func() { var p *T; a, p.n = 7, 1 })
	fmt.Println(a, b)
	switch v := t("sw"); {
	case t("c1") == 5, t("c2") == 2:
		fmt.Println("hit", v)
	case t("c3") == 3:
	}
	dump("switch")
	switch t("tag") {
	case t("x"), t("y"):
	case t("z"):
	default:
		t("def")
	}
	dump("switch tag")
	for i, v := range []int{t("r1"), t("r2")} {
		_, _ = i, v
	}
	dump("range")
	arr := [3]int{1, 2, 3}
	for i, v := range arr {
		arr[2] = 10
		if i == 2 {
			fmt.Println(v)
		}
	}
	for i, v := range &arr {
		arr[2] = 20
		if i == 2 {
			fmt.Println(v)
		}
	}
	sl := []int{1, 2, 3}
	for i := range sl {
		sl = append(sl, i)
	}
	fmt.Println(sl)
	for i, r := range "aé\xffz" {
		fmt.Print(i, ":", r, " ")
	}
	fmt.Println()
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { i += 10; return i })
	}
	for _, f := range fs {
		fmt.Print(f(), f(), " ")
	}
	fmt.Println()
	const big = 1 << 62
	fmt.Println(big>>60, -7/2, -7%3, 7&^5, 1<<3|1, 'a'+1, "s"+"t", 5.0/2, 5/2, 5/2.0, 1e3, len("héllo"), complex(1, 2)*2i)
	var u8 uint8 = 200
	var i8 int8 = -128
	fmt.Println(u8+100, i8-1, -i8, i8/-1, u8<<1, u8>>1, ^u8, i8>>1, uint16(i8), uint8(i8), int8(u8))
	fmt.Println(1.0*8 == 8, 7/2*2.0, uint32(1)<<31, int64(1)<<40, 0x1p-2, 0b101, 0o17, 1_000)
}
