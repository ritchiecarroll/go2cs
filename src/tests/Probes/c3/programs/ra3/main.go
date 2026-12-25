package main

import (
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"
)

type base struct{ ID int }

func (b *base) Bump()  { b.ID++ }
func (b base) Id() int { return b.ID }

type list[T any] struct{ items []T }

func (l *list[T]) Add(v T)  { l.items = append(l.items, v) }
func (l *list[T]) Len() int { return len(l.items) }

func mk(n int) any {
	return struct {
		X int
		A [2]int
	}{n, [2]int{n, n}}
}
func emb() any {
	return struct {
		base
		Tag string
	}{base{1}, "t"}
}
func embGen() any {
	return struct {
		*list[int]
		N int
	}{&list[int]{[]int{1, 2}}, 2}
}
func embMu() any {
	return &struct {
		sync.Mutex
		N int
	}{N: 3}
}
func embRd() any {
	return struct {
		io.Reader
		n int
	}{strings.NewReader("xyz"), 3}
}

var pkgVar = mk(4).(struct {
	X int
	A [2]int
})
var pkgOK bool

func init() {
	_, pkgOK = mk(5).(struct {
		X int
		A [2]int
	})
}

type holder struct{ v any }

func (h holder) get() struct {
	X int
	A [2]int
} {
	return h.v.(struct {
		X int
		A [2]int
	})
}

func pass(s struct {
	X int
	A [2]int
}) int { return s.X + s.A[1] }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			_, isTA := r.(*runtime.TypeAssertionError)
			fmt.Println(name, "PANIC", isTA, r)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

func main() {
	try("pkg var", func() { fmt.Println(pkgVar.X, pkgVar.A, pkgOK) })
	try("method", func() { h := holder{mk(6)}; g := h.get(); g.A[0] = 9; fmt.Println(g.A, h.v) })
	try("pass", func() {
		fmt.Println(pass(mk(7).(struct {
			X int
			A [2]int
		})))
	})
	try("chain", func() {
		fmt.Println(mk(8).(struct {
			X int
			A [2]int
		}).A[1])
	})
	try("if else", func() {
		if v, ok := mk(9).(struct{ X, Y int }); ok {
			fmt.Println("bad", v)
		} else if w, ok := mk(9).(struct {
			X int
			A [2]int
		}); ok {
			fmt.Println("good", w.X, v)
		}
	})
	try("embed generic", func() {
		v := embGen().(struct {
			*list[int]
			N int
		})
		v.Add(3)
		fmt.Println(v.Len(), v.N, v.items)
	})
	try("embed reader", func() {
		v := embRd().(struct {
			io.Reader
			n int
		})
		b := make([]byte, v.n)
		k, err := v.Read(b)
		fmt.Println(k, err, string(b))
		_, isR := any(v).(io.Reader)
		fmt.Println(isR)
	})
	try("switch empty body", func() {
		switch mk(1).(type) {
		case struct {
			X int
			A [2]int
		}:
		default:
			fmt.Print("wrong ")
		}
		fmt.Println("done")
	})
	try("switch init", func() {
		switch x := mk(3); y := x.(type) {
		case int, struct {
			X int
			A [2]int
		}, string:
			fmt.Printf("%T %v\n", y, y)
		}
	})
	try("switch order", func() {
		for _, x := range []any{emb(), embGen(), embRd(), mk(1), struct{}{}, 3} {
			switch v := x.(type) {
			case struct{}:
				fmt.Print("empty ")
			case interface{ Id() int }:
				fmt.Print("id", v.Id(), " ")
			case struct {
				base
				Tag string
			}:
				fmt.Print("base ")
			case io.Reader:
				fmt.Print("reader ")
			case struct {
				*list[int]
				N int
			}:
				fmt.Print("list", v.Len(), " ")
			case int:
				fmt.Print("int")
			default:
				fmt.Print("default ")
			}
		}
		fmt.Println()
	})
	try("nil", func() { var x any; _, ok := x.(struct{ X int }); fmt.Println(ok) })
	try("nil panics", func() { var x any; _ = x.(struct{ X int }) })
	try("int panics", func() { _ = any(3).(struct{ X int }) })
	try("other panics", func() { _ = mk(1).(struct{ X int }) })
	try("tag panics", func() {
		_ = any(struct{ X int }{1}).(struct {
			X int `a:"b"`
		})
	})
	try("goroutine", func() {
		var wg sync.WaitGroup
		var mu sync.Mutex
		sum := 0
		for i := range 50 {
			wg.Go(func() {
				v := mk(i).(struct {
					X int
					A [2]int
				})
				mu.Lock()
				sum += v.A[1]
				mu.Unlock()
			})
		}
		wg.Wait()
		fmt.Println(sum)
	})
	try("embed mutex ptr", func() {
		_, ok := embMu().(*struct {
			sync.Mutex
			N int
		})
		fmt.Println(ok)
	})
}
