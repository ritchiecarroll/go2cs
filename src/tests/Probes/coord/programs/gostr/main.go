package main

import (
	"fmt"
	"sync"
)

type Str string

type any2 = any

type Anything interface{}

var mu sync.Mutex

var wg sync.WaitGroup

func show(x any) {
	mu.Lock()
	fmt.Printf("show %T %v\n", x, x)
	mu.Unlock()
	wg.Done()
}

func show2(x any, y any) { show(fmt.Sprintf("%T %v %T %v", x, x, y, y)) }

func ret(x any) int { show(x); return 1 }

func variadic(xs ...any) { show(len(xs)); }

type T struct{ n int }

func (t T) val(x any)  { show(x) }
func (t *T) ptr(x any) { show(x) }

type I interface{ val(any) }

func each(f func()) { wg.Add(1); f(); wg.Wait() }

func generic[E any](e E) { go show(e) }

func generic2[E any](e E) { go func(x any) { show(x) }(e) }

func main() {
	s, n, t := "text", Str("named"), T{1}
	f := show
	var i I = t
	each(func() { go show("const") })
	each(func() { go show(s) })
	each(func() { go show(n) })
	each(func() { go show(s + "!") })
	each(func() { go show2(s, n) })
	each(func() { go ret(s) })
	each(func() { go variadic(s) })
	each(func() { go t.val(s) })
	each(func() { go (&t).ptr(s) })
	each(func() { go i.val(s) })
	each(func() { go f(s) })
	each(func() { go func(x any) { show(x) }(s) })
	each(func() { go func(x any) { show(x) }("lit") })
	each(func() { go func(x any) { show(x) }(n) })
	each(func() { go func(x any2) { show(x) }(s) })
	each(func() { go func(x Anything) { show(x) }(s) })
	each(func() { go func(x interface{}) { show(x) }(s) })
	each(func() { go func(x any, y int) { show(x) }(s, 1) })
	each(func() { go func(x any) int { show(x); return 2 }(s) })
	each(func() { go func(x ...any) { show(x[0]) }(s) })
	each(func() { go func(x any) { show(x) }([]byte("bytes")) })
	each(func() { go func(x any) { show(x) }(nil) })
	each(func() { go func(x any) { show(x) }(fmt.Sprint("call")) })
	each(func() { go func(x string) { show(x) }(s) })
	each(func() { go func(x Str) { show(x) }("untyped") })
	each(func() { go func(x fmt.Stringer) { show(x) }(nil) })
	each(func() { go func(x error) { show(x) }(fmt.Errorf("err")) })
	each(func() { generic(s) })
	each(func() { generic2(s) })
	each(func() { generic2(n) })
	each(func() { defer show(s) })
	each(func() { defer func(x any) { show(x) }(s) })
	each(func() { defer t.val(s) })
	each(func() { g := func(x any) { show(x) }; go g(s) })
	each(func() { x := any(s); go show(x) })
	each(func() {
		for _, v := range []string{"loop"} {
			go func(x any) { show(x) }(v)
		}
	})
}
