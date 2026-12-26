package main

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"dfr/lib"
)

type Buf = bytes.Buffer
type Mu = sync.Mutex
type Out = lib.Outer
type G = lib.Gen[string]

type W struct {
	lib.Outer
	Buf
	mu Mu
}

type Deep struct{ W }

type D2 struct {
	*Deep
	k int
}

func idx(s string, i int) int { fmt.Println("idx", s, i); return i }

func f1() (w W) {
	w.N = 1
	defer func() { fmt.Println("f1 end", w.N, w.Buf.String()) }()
	defer w.Bump(idx("a", 1))
	defer w.Show("early")
	w.N = 10
	defer w.Bump(idx("b", 2))
	defer w.WriteString("tail")
	return
}

func f2() {
	a := []Out{lib.Make(1), lib.Make(2), lib.Make(3)}
	i := 0
	defer func() { fmt.Println("f2", a[0].N, a[1].N, a[2].N) }()
	defer a[i].Bump(5)
	i++
	defer a[i].Bump(7)
	defer a[i].Show("saved")
	a[i].N = 99
	i++
	b := a
	a = append(a, lib.Make(4))
	defer b[idx("b", i)].Bump(9)
}

func f3() {
	d := &Deep{}
	x := D2{Deep: d}
	defer func() { fmt.Println("f3", d.N, x.Deep.N) }()
	defer x.Bump(3)
	defer x.Show("x")
	x.Deep = &Deep{}
	x.N = 50
	defer x.Bump(4)
	m := map[string]*Deep{"q": d}
	defer m["q"].Bump(100)
	m["q"] = nil
}

func f4() {
	var b Buf
	var g G
	h := lib.Holds[[2]int]{}
	p := lib.NewPtr(4)
	func() {
		defer b.WriteString("z")
		defer g.Set("late")
		defer h.Set([2]int{1, 2})
		defer func() { p.Bump(1) }()
		p = lib.NewPtr(40)
		b.WriteString("a")
	}()
	fmt.Println("f4", b.String(), g.V, h.V, p.N)
}

func f5() {
	var wg sync.WaitGroup
	var w W
	arr := [3]W{}
	for i := range arr {
		wg.Add(1)
		go func() { defer wg.Done(); defer arr[i].mu.Unlock(); arr[i].mu.Lock(); arr[i].N = i * 2 }()
	}
	wg.Wait()
	w.mu.Lock()
	done := make(chan int)
	go func() { w.mu.Unlock() }()
	go func() { w.mu.Lock(); close(done) }()
	<-done
	fmt.Println("f5", arr[0].N, arr[1].N, arr[2].N)
}

func f6() {
	an := struct {
		lib.Outer
		t int
	}{lib.Make(6), 1}
	q := &an
	defer func() { fmt.Println("f6", an.N) }()
	defer q.Bump(1)
	defer q.Show("q")
	an.N = 60
	f := q.Bump
	g := q.Show
	q = nil
	f(2)
	g("val")
	var s lib.Shower = &an
	an.N = 70
	s.Show("iface")
	defer func() { fmt.Println("rec", recover() != nil) }()
	defer q.Show("nil")
}

type chans struct {
	In  <-chan int
	Out chan<- int
	M   map[string]<-chan [3]int
}

func f7() {
	var c chans
	v := reflect.ValueOf(&c).Elem()
	for i := 0; i < v.NumField(); i++ {
		fmt.Println(v.Field(i).Type(), v.Type().Field(i).Type == v.Field(i).Type())
	}
	var a, b any = c.In, c.Out
	fmt.Printf("%T %T %v %v\n", a, b, a == any((<-chan int)(nil)), reflect.DeepEqual(a, b))
	fmt.Println(reflect.DeepEqual(c, chans{}), reflect.DeepEqual(&c, &chans{M: map[string]<-chan [3]int{}}))
	_, ok := a.(chan int)
	_, ok2 := a.(<-chan int)
	fmt.Println(ok, ok2)
	fmt.Println(reflect.DeepEqual([]any{[0]int{}, [2][]int{}}, []any{[0]int{}, [2][]int{}}),
		reflect.DeepEqual(reflect.ValueOf(3), reflect.ValueOf(3)), reflect.TypeFor[map[[2]int]Out]())
	func() {
		defer func() { fmt.Println(recover()) }()
		var x any = [2]int{}
		_ = x.(Named)
	}()
	fmt.Println(strings.Repeat("=", 5))
}

type Named [3]int

type nilf struct{ nil int }

func f8() {
	xs := []nilf{{nil: 3}}
	ms := []map[[2]int]string{{{1, 2}: "a"}, nil}
	fmt.Println(xs, xs[0].nil, ms[0][[2]int{1, 2}], len(ms[1]))
}

func main() { f1(); f2(); f3(); f4(); f5(); f6(); f7(); f8() }
