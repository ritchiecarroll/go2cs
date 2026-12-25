package main

import (
	"errors"
	"fmt"
	"time"
)

type item struct{ N int }
type nm string

func (n nm) Name() string { return string(n) }

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", fmt.Sprint(r)[:30])
		}
	}()
	f()
}

// makers
func nilNext() any {
	return struct {
		N    int
		Next *struct{ N int }
	}{N: 1}
}
func setNext() any {
	return struct {
		N    int
		Next *struct{ N int }
	}{2, &struct{ N int }{3}}
}
func nilAll() any {
	return struct {
		S []struct{ N int }
		M map[string]struct{ N int }
		C chan struct{ N int }
		F func(struct{ N int }) int
	}{}
}
func table() any {
	return struct {
		Name  string
		Cases []struct{ In, Out int }
	}{"t", []struct{ In, Out int }{{1, 2}, {3, 4}}}
}
func emptyTable() any {
	return struct {
		Name  string
		Cases []struct{ In, Out int }
	}{"e", []struct{ In, Out int }{}}
}
func arrays() any {
	return struct {
		A [2]struct{ N int }
		B [2][2]struct{ S []int }
	}{[2]struct{ N int }{{1}, {2}}, [2][2]struct{ S []int }{{{[]int{1}}, {}}, {}}}
}
func plain() any {
	return struct {
		S  []int
		M  map[string]*item
		P  *item
		C  chan int
		F  func(int) int
		E  error
		T  time.Duration
		X  any
		ps []string
	}{[]int{1}, map[string]*item{"a": {1}}, &item{2}, make(chan int, 1), func(i int) int { return i + 1 }, errors.New("e"), time.Second, 5, []string{"q"}}
}
func ifc() any {
	return struct{ I interface{ Name() string } }{nm("ifc")}
}
func nested() any {
	return struct {
		In struct {
			X int
			L []int
		}
	}{struct {
		X int
		L []int
	}{1, []int{2}}}
}
func empty() any { return struct{ A [0]struct{ N int } }{} }

func signal() any { return struct{ Done chan struct{} }{make(chan struct{})} }
func set() any    { return struct{ Seen map[string]struct{} }{map[string]struct{}{"k": {}}} }
func anyInside() any {
	return struct{ V any }{struct{ N int }{4}}
}
func listAny() any { return struct{ V []any }{[]any{struct{ N int }{4}}} }

func kind(v any) string {
	switch v := v.(type) {
	case struct {
		Name  string
		Cases []struct{ In, Out int }
	}:
		return fmt.Sprint("table ", v.Name, len(v.Cases))
	case struct {
		N    int
		Next *struct{ N int }
	}:
		return fmt.Sprint("node ", v.N, v.Next == nil)
	case struct{ N int }:
		return "n"
	}
	return "other"
}

func main() {
	try("nilNext", func() {
		v, ok := nilNext().(struct {
			N    int
			Next *struct{ N int }
		})
		fmt.Println("nilNext", ok, v.N, v.Next == nil)
	})
	try("setNext", func() {
		v, ok := setNext().(struct {
			N    int
			Next *struct{ N int }
		})
		fmt.Println("setNext", ok, v.N, v.Next.N)
	})
	try("nilAll", func() {
		v, ok := nilAll().(struct {
			S []struct{ N int }
			M map[string]struct{ N int }
			C chan struct{ N int }
			F func(struct{ N int }) int
		})
		fmt.Println("nilAll", ok, v.S == nil, v.M == nil, v.C == nil, v.F == nil, len(v.M))
	})
	try("arrays", func() {
		src := arrays()
		v, ok := src.(struct {
			A [2]struct{ N int }
			B [2][2]struct{ S []int }
		})
		v.A[0].N = 9
		v.B[0][0].S[0] = 8
		v.B[1][1].S = []int{1}
		w := src.(struct {
			A [2]struct{ N int }
			B [2][2]struct{ S []int }
		})
		fmt.Println("arrays", ok, v, w)
	})
	try("plain", func() {
		v, ok := plain().(struct {
			S  []int
			M  map[string]*item
			P  *item
			C  chan int
			F  func(int) int
			E  error
			T  time.Duration
			X  any
			ps []string
		})
		fmt.Println("plain", ok, v.S, v.M["a"].N, v.P.N, cap(v.C), v.F(1), v.E, v.T, v.X, v.ps)
	})
	try("ifc", func() { v, ok := ifc().(struct{ I interface{ Name() string } }); fmt.Println("ifc", ok, v.I.Name()) })
	try("nested", func() {
		v, ok := nested().(struct {
			In struct {
				X int
				L []int
			}
		})
		fmt.Println("nested", ok, v)
	})
	try("empty", func() { v, ok := empty().(struct{ A [0]struct{ N int } }); fmt.Println("empty", ok, len(v.A)) })
	try("signal", func() { v, ok := signal().(struct{ Done chan struct{} }); close(v.Done); fmt.Println("signal", ok) })
	try("set", func() { v, ok := set().(struct{ Seen map[string]struct{} }); fmt.Println("set", ok, len(v.Seen), v.Seen) })
	try("anyInside", func() {
		v, ok := anyInside().(struct{ V any })
		_, ok2 := v.V.(struct{ N int })
		fmt.Println("anyInside", ok, ok2)
	})
	try("listAny", func() { v, ok := listAny().(struct{ V []any }); fmt.Println("listAny", ok, v) })
	for _, v := range []any{nilNext(), setNext(), 5} {
		try("kind", func() { fmt.Println("kind", kind(v)) })
	}
	try("kind table", func() { fmt.Println("kind table", kind(table())) })
	try("kind empty", func() { fmt.Println("kind empty", kind(emptyTable())) })
	try("table", func() {
		v, ok := table().(struct {
			Name  string
			Cases []struct{ In, Out int }
		})
		fmt.Println("table", ok, v)
	})
}
