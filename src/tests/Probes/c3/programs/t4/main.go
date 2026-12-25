package main

import "fmt"

type T struct{ a [2]int }

func rc() ([2]int, bool)          { c := make(chan [2]int); close(c); v, ok := <-c; return v, ok }
func rt(x any) ([2]int, bool)     { v, ok := x.([2]int); return v, ok }
func named(x any) (v [2]int, ok bool) { v, ok = x.([2]int); return }

func main() {
	c := make(chan [2]int)
	ct := make(chan T)
	close(c)
	close(ct)
	v := <-c
	fmt.Println("01", v)
	v, ok := <-c
	fmt.Println("02", v, ok, v == [2]int{})
	v2, ok := <-c
	fmt.Println("03", v2, ok)
	t, ok := <-ct
	fmt.Println("04", t, ok)
	select {
	case z, ok := <-c:
		fmt.Println("05", z, ok)
	}
	select {
	case z := <-c:
		fmt.Println("06", z)
	}
	if z, ok := <-c; !ok {
		fmt.Println("07", z, len(z))
	}
	a, ok := any(1).([2]int)
	fmt.Println("08", a, ok)
	if a, ok := any(1).([2]int); !ok {
		fmt.Println("09", a, a == [2]int{})
	}
	b, ok := any(1).(T)
	fmt.Println("10", b, ok)
	b, _ = any(1).(T)
	fmt.Println("11", b)
	m := map[string][2]int{}
	d, ok := m["a"]
	d[1] = 1
	fmt.Println("12", d, ok, m["b"])
	x, y := rc()
	fmt.Println("13", x, y)
	x, y = rt(1)
	fmt.Println("14", x, y)
	x, y = named(1)
	fmt.Println("15", x, y)
	x, ok = any([3]int{}).([2]int)
	fmt.Println("16", x, ok)
	var g [2]int
	g, ok = any(1).([2]int)
	fmt.Println("17", g, ok)
	h, ok := any(1).([2][2]int)
	fmt.Println("18", h, ok)
	mm := map[string]map[string][2]int{}
	fmt.Println("19", mm["a"]["b"])
	for z := range c {
		fmt.Println(z)
	}
	var arr [2]chan [1]string
	arr[0] = make(chan [1]string)
	close(arr[0])
	q, ok := <-arr[0]
	fmt.Printf("20 %q %v\n", q, ok)
}
