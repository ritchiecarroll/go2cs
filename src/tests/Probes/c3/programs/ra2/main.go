package main

import (
	"fmt"
	"ra2/other"
)

type color int

func (c color) String() string { return fmt.Sprintf("color(%d)", int(c)) }

type row struct {
	name string
	cfg  struct {
		A, B int
		T    []string
	}
}

var table = []struct {
	name string
	val  any
}{{"a", 1}, {"b", "two"}}

func fromTable(i int) any { return table[i] }
func rows() any {
	r := row{name: "r"}
	r.cfg.A, r.cfg.B, r.cfg.T = 1, 2, []string{"t"}
	return r.cfg
}
func uptr() any   { return struct{ X uintptr }{1} }
func uns() any    { return struct{ X uint }{1} }
func i32() any    { return struct{ X rune }{65} }
func by() any     { return struct{ X byte }{65} }
func bs() any     { return struct{ X []byte }{[]byte("hi")} }
func grid() any   { return struct{ G [2][3]int }{[2][3]int{{1}, {2}}} }
func slArr() any  { return struct{ G [][2]int }{[][2]int{{1, 2}}} }
func mpArr() any  { return struct{ G map[string][2]int }{map[string][2]int{"a": {1, 2}}} }
func kyArr() any  { return struct{ G map[[2]int]string }{map[[2]int]string{{1, 2}: "a"}} }
func ptArr() any  { return struct{ G *[2]int }{&[2]int{1, 2}} }
func chArr() any  { return struct{ G chan [2]int }{make(chan [2]int, 1)} }
func fnArr() any  { return struct{ G func([2]int) }{func([2]int) {}} }
func nilSl() any  { return struct{ G [][2]int }{} }
func nilMp() any  { return struct{ G map[string][2]int }{} }
func nilPt() any  { return struct{ G *[2]int }{} }
func recv() any   { return struct{ C <-chan int }{make(chan int, 1)} }
func chch() any   { return struct{ C chan (<-chan int) }{make(chan (<-chan int), 1)} }
func slch() any   { return struct{ C []chan<- int }{[]chan<- int{nil}} }
func nilch() any  { return struct{ C chan<- int }{} }
func nilch2() any { return struct{ C chan int }{} }
func colr() any   { return struct{ C color }{3} }
func deep() any {
	return struct {
		A struct {
			B struct {
				C [2]int
				s []int
			}
		}
	}{struct {
		B struct {
			C [2]int
			s []int
		}
	}{struct {
		C [2]int
		s []int
	}{[2]int{1, 2}, []int{3}}}}
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

func sw(x any) string {
	switch v := x.(type) {
	case struct{ X uint }, struct{ X byte }:
		return fmt.Sprintf("uint or byte %T", v)
	case struct{ X uintptr }:
		return fmt.Sprint("uintptr ", v.X)
	case nil, struct{ X rune }:
		return fmt.Sprint("nil or rune ", v)
	case error:
		return "error"
	case struct{ C color }:
		return "color " + v.C.String()
	case fmt.Stringer:
		return "stringer " + v.String()
	case struct{ C chan<- int }:
		return "send"
	case struct{ C chan int }:
		return "both"
	case struct {
		A, B int
		T    []string
	}:
		return fmt.Sprint("cfg ", v.A, v.T)
	case struct{ G [2][3]int }:
		v.G[0][0] = 77
		return fmt.Sprint("grid ", v.G)
	}
	return "none"
}

func main() {
	try("exported", func() { v, ok := other.Exported().(struct{ X, Y int }); fmt.Println(v.X, v.Y, ok) })
	try("unexported", func() { v, ok := other.Unexported().(struct{ x, Y int }); fmt.Println(v.x, v.Y, ok) })
	try("unexported there", func() { fmt.Println(other.IsUnexported(struct{ x, Y int }{1, 2})) })
	try("unexported own", func() { fmt.Println(other.IsUnexported(other.Unexported())) })
	try("exported there", func() { fmt.Println(other.IsExported(struct{ X, Y int }{1, 2})) })
	try("embedded", func() { v, ok := other.Embedded().(struct{ other.Num }); fmt.Println(v.N, v.Show(), ok) })
	try("nested unexp", func() { _, ok := other.Nested().(struct{ In struct{ n int } }); fmt.Println(ok) })
	try("nested exp", func() { v, ok := other.NestedExp().(struct{ In struct{ N int } }); fmt.Println(v.In.N, ok) })
	try("blank other pkg", func() {
		_, ok := other.Blank().(struct {
			_ int
			X int
		})
		fmt.Println(ok)
	})
	try("which", func() {
		fmt.Println(other.Which(other.Unexported()), other.Which(struct{ x, Y int }{3, 4}), other.Which(struct{ X, Y int }{3, 4}), other.Which(other.NestedExp()), other.Which(nil))
	})
	try("table", func() {
		v, ok := fromTable(1).(struct {
			name string
			val  any
		})
		fmt.Println(v.name, v.val, ok)
	})
	try("field type", func() {
		v, ok := rows().(struct {
			A, B int
			T    []string
		})
		fmt.Println(v, ok)
	})
	try("range local", func() {
		var xs []any
		for _, t := range []struct {
			n string
			v int
		}{{"q", 1}, {"w", 2}} {
			xs = append(xs, t)
		}
		for _, x := range xs {
			fmt.Print(x.(struct {
				n string
				v int
			}).n, " ")
		}
		fmt.Println()
	})
	try("uintptr as uint", func() { _, ok := uptr().(struct{ X uint }); fmt.Println(ok) })
	try("uint as uintptr", func() { _, ok := uns().(struct{ X uintptr }); fmt.Println(ok) })
	try("uint as uint", func() { _, ok := uns().(struct{ X uint }); fmt.Println(ok) })
	try("rune as int32", func() { v, ok := i32().(struct{ X int32 }); fmt.Println(v.X, ok) })
	try("byte as uint8", func() { v, ok := by().(struct{ X uint8 }); fmt.Println(v.X, ok) })
	try("bytes as uint8s", func() { v, ok := bs().(struct{ X []uint8 }); fmt.Println(string(v.X), ok) })
	try("grid same", func() { v, ok := grid().(struct{ G [2][3]int }); fmt.Println(v.G, ok) })
	try("grid other", func() { _, ok := grid().(struct{ G [2][4]int }); fmt.Println(ok) })
	try("slice arr same", func() { v, ok := slArr().(struct{ G [][2]int }); fmt.Println(v.G, ok) })
	try("slice arr other", func() { _, ok := slArr().(struct{ G [][3]int }); fmt.Println(ok) })
	try("map arr same", func() { v, ok := mpArr().(struct{ G map[string][2]int }); fmt.Println(v.G, ok) })
	try("map arr other", func() { _, ok := mpArr().(struct{ G map[string][3]int }); fmt.Println(ok) })
	try("key arr same", func() { v, ok := kyArr().(struct{ G map[[2]int]string }); fmt.Println(v.G, ok) })
	try("key arr other", func() { _, ok := kyArr().(struct{ G map[[3]int]string }); fmt.Println(ok) })
	try("ptr arr same", func() { v, ok := ptArr().(struct{ G *[2]int }); fmt.Println(*v.G, ok) })
	try("ptr arr other", func() { _, ok := ptArr().(struct{ G *[3]int }); fmt.Println(ok) })
	try("chan arr same", func() { _, ok := chArr().(struct{ G chan [2]int }); fmt.Println(ok) })
	try("chan arr other", func() { _, ok := chArr().(struct{ G chan [3]int }); fmt.Println(ok) })
	try("func arr same", func() { _, ok := fnArr().(struct{ G func([2]int) }); fmt.Println(ok) })
	try("func arr other", func() { _, ok := fnArr().(struct{ G func([3]int) }); fmt.Println(ok) })
	try("nil slice arr", func() {
		_, ok := nilSl().(struct{ G [][2]int })
		_, ok2 := nilSl().(struct{ G [][3]int })
		fmt.Println(ok, ok2)
	})
	try("nil map arr", func() {
		_, ok := nilMp().(struct{ G map[string][2]int })
		_, ok2 := nilMp().(struct{ G map[string][3]int })
		fmt.Println(ok, ok2)
	})
	try("nil ptr arr", func() {
		_, ok := nilPt().(struct{ G *[2]int })
		_, ok2 := nilPt().(struct{ G *[3]int })
		fmt.Println(ok, ok2)
	})
	try("recv", func() {
		_, ok := recv().(struct{ C <-chan int })
		_, ok2 := recv().(struct{ C chan int })
		fmt.Println(ok, ok2)
	})
	try("chan of recv", func() {
		_, ok := chch().(struct{ C chan (<-chan int) })
		_, ok2 := chch().(struct{ C chan chan int })
		fmt.Println(ok, ok2)
	})
	try("slice of send", func() {
		_, ok := slch().(struct{ C []chan<- int })
		_, ok2 := slch().(struct{ C []chan int })
		fmt.Println(ok, ok2)
	})
	try("nil send", func() {
		_, ok := nilch().(struct{ C chan<- int })
		_, ok2 := nilch().(struct{ C chan int })
		fmt.Println(ok, ok2)
	})
	try("deep", func() {
		h := deep()
		v, ok := h.(struct {
			A struct {
				B struct {
					C [2]int
					s []int
				}
			}
		})
		v.A.B.C[0] = 50
		v.A.B.s[0] = 60
		fmt.Println(v, ok, h)
	})
	try("grid mutate", func() { h := grid(); v := h.(struct{ G [2][3]int }); v.G[1][1] = 9; fmt.Println(v.G, h) })
	for i, x := range []any{uptr(), uns(), by(), i32(), nil, colr(), color(4), nilch(), nilch2(), rows(), grid(), fmt.Errorf("e"), other.Exported()} {
		try(fmt.Sprint("switch ", i), func() { fmt.Println(sw(x)) })
	}
	h := grid()
	try("switch copy", func() { fmt.Println(sw(h), h) })
}
