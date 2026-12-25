package main

import (
	"fmt"
	"reflect"
)

type pair [2]int
type feed chan [2]int
type nfeed chan pair

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic", r)
		}
	}()
	f()
}

func dump(name string, c any) {
	try(name, func() {
		v := reflect.ValueOf(c)
		fmt.Println(name, v.Type(), v.Type().Elem(), v.Len(), v.Cap())
		for range 3 {
			x, ok := v.TryRecv()
			if !x.IsValid() {
				fmt.Println(name, "invalid", ok)
				return
			}
			fmt.Printf("%s %v %v %v %T\n", name, x.Type(), ok, x.Interface(), x.Interface())
			fmt.Println(name, x.IsZero(), x.Kind(), reflect.DeepEqual(x.Interface(), reflect.Zero(v.Type().Elem()).Interface()))
			if x.Kind() == reflect.Array {
				p := reflect.New(x.Type()).Elem()
				p.Set(x)
				fmt.Println(name, x.Len(), x.Type().Len(), p.Len(), p.Interface() == x.Interface())
				if x.Len() > 0 {
					fmt.Println(name, x.Index(x.Len()-1).Interface(), x.Index(0).Type())
				}
			}
		}
	})
}

func main() {
	a := make(chan [2]int, 2)
	a <- [2]int{1, 2}
	close(a)
	dump("a", a)
	dump("ro", (<-chan [2]int)(a))
	f := make(feed, 1)
	f <- [2]int{3, 4}
	close(f)
	dump("f", f)
	n := make(nfeed, 1)
	n <- pair{3, 4}
	close(n)
	dump("n", n)
	sl := make(chan [][2]int, 2)
	sl <- [][2]int{{1, 2}}
	close(sl)
	dump("sl", sl)
	try("sl2", func() {
		s2 := make(chan [][2]int, 1)
		s2 <- [][2]int{{1, 2}}
		x, _ := reflect.ValueOf(s2).Recv()
		fmt.Println(x.Type().Elem().Len(), x.Index(0).Len(), reflect.MakeSlice(x.Type(), 2, 2).Interface())
	})
	mm := make(chan map[string][2]int, 1)
	mm <- map[string][2]int{"a": {1, 2}}
	close(mm)
	dump("mm", mm)
	mk := make(chan map[[2]int]string, 1)
	mk <- map[[2]int]string{{1, 2}: "a"}
	close(mk)
	dump("mk", mk)
	pp := make(chan *[2]int, 1)
	pp <- &[2]int{5, 6}
	close(pp)
	try("pp", func() {
		x, _ := reflect.ValueOf(pp).Recv()
		fmt.Println(x.Type(), x.Elem().Len(), x.Elem().Interface())
		x, _ = reflect.ValueOf(pp).Recv()
		fmt.Println(x.Type(), x.IsNil(), x.Type().Elem().Len())
	})
	d := make(chan [2][3]string, 1)
	d <- [2][3]string{{"a"}}
	close(d)
	dump("d", d)
	cc := make(chan chan [2]int, 1)
	cc <- a
	close(cc)
	try("cc", func() {
		x, _ := reflect.ValueOf(cc).Recv()
		y, ok := x.Recv()
		fmt.Println(x.Type(), y.Interface(), ok, y.Type())
		x, _ = reflect.ValueOf(cc).Recv()
		fmt.Println(x.Type(), x.IsNil())
	})
	in := make(chan int, 1)
	in <- 4
	close(in)
	dump("in", in)
	st := make(chan struct{ A [2]int }, 1)
	close(st)
	dump("st", st)
	an := make(chan any, 2)
	an <- [2]int{1, 2}
	an <- nil
	close(an)
	try("an", func() {
		x, _ := reflect.ValueOf(an).Recv()
		fmt.Println(x.Type(), x.Elem().Type(), x.Elem().Len())
		x, ok := reflect.ValueOf(an).Recv()
		fmt.Println(x.Type(), x.IsNil(), ok)
	})

	for _, t := range []reflect.Type{reflect.TypeFor[chan [2]int](), reflect.TypeFor[feed](), reflect.TypeFor[nfeed](), reflect.TypeFor[chan [2][3]int](), reflect.TypeFor[chan [][2]int](), reflect.TypeFor[chan map[[2]int][3]int](), reflect.TypeFor[chan int](), reflect.TypeFor[chan string](), reflect.TypeFor[chan *[2]int]()} {
		try("mc "+t.String(), func() {
			m := reflect.MakeChan(t, 1)
			fmt.Println("mc", m.Type(), m.Type() == t, m.Cap())
			m.Send(reflect.New(t.Elem()).Elem())
			m.Close()
			x, ok := m.Recv()
			fmt.Println(x.Type(), ok, x.IsZero(), x.Type() == t.Elem())
			x, ok = m.Recv()
			fmt.Println(x.Type(), ok, x.IsZero(), x.Type() == t.Elem())
			if m.Type().Name() != "" { return }
			i, x, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: m}})
			fmt.Println(i, x.Type(), ok, x.IsZero())
		})
	}
	try("mi", func() {
		m := reflect.MakeChan(reflect.TypeFor[feed](), 0)
		q := m.Interface().(feed)
		close(q)
		z := <-q
		z[1] = 5
		fmt.Println(z)
		m2 := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeFor[[2]int]()), 1)
		q2 := m2.Interface().(chan [2]int)
		q2 <- [2]int{1, 2}
		close(q2)
		fmt.Println(<-q2, <-q2)
		m3 := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.ArrayOf(3, reflect.TypeFor[string]())), 1)
		m3.Close()
		x, ok := m3.Recv()
		fmt.Println(x.Len(), ok, x.Type())
	})
	open := make(chan [2]int, 1)
	i, x, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(open)}, {Dir: reflect.SelectDefault}})
	fmt.Println(i, x.IsValid(), ok)
	i, x, ok = reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(open), Send: reflect.ValueOf([2]int{4, 5})}})
	fmt.Println(i, x.IsValid(), ok)
	i, x, ok = reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(in)}, {Dir: reflect.SelectSend, Chan: reflect.ValueOf(open), Send: reflect.ValueOf([2]int{4, 5})}})
	fmt.Println(i, x.Interface(), ok)
	i, x, ok = reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(open)}})
	fmt.Println(i, x.Interface(), ok, x.Type().Len())
	var cv = reflect.ValueOf(a).Convert(reflect.TypeFor[<-chan [2]int]())
	x, ok = cv.Recv()
	fmt.Println(x.Interface(), ok, cv.Type())
}
