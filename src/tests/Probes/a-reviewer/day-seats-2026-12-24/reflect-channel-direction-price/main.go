// The price of reflect's Call and of a bound method where a parameter is a channel, beside the same with an int
// parameter: ns for each. PW_N scales the counts (default 100).
package main

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"time"
)

type T struct{ n int }

func (t T) Chan(c chan<- int) int { return cap(c) + t.n }
func (t T) Int(n int) int         { return n + t.n }

func fChan(c chan<- int) int         { return cap(c) }
func fRecv(c <-chan int) int         { return cap(c) }
func fInt(n int) int                 { return n }
func fVar(n int, cs ...chan int) int { return n + len(cs) }

var scale = 100
var check int

func bench(name string, n int, f func()) {
	n = n * scale / 100
	t := time.Now()
	for i := 0; i < n; i++ {
		f()
	}
	d := time.Since(t)
	fmt.Printf("%-58s %9.1f ns\n", name, float64(d.Nanoseconds())/float64(n))
}

func main() {
	if n, err := strconv.Atoi(os.Getenv("PW_N")); err == nil {
		scale = n
	}
	c := make(chan int, 1)
	tv := reflect.ValueOf(T{1})
	ca := []reflect.Value{reflect.ValueOf((chan<- int)(c))}
	cb := []reflect.Value{reflect.ValueOf(c)}
	ra := []reflect.Value{reflect.ValueOf((<-chan int)(c))}
	ia := []reflect.Value{reflect.ValueOf(3)}
	va := []reflect.Value{reflect.ValueOf(3), reflect.ValueOf(c), reflect.ValueOf(c)}
	vChan, vRecv, vInt, vVar := reflect.ValueOf(fChan), reflect.ValueOf(fRecv), reflect.ValueOf(fInt), reflect.ValueOf(fVar)
	lit := reflect.ValueOf(func(c chan<- int) int { return cap(c) })
	mChan, mInt := tv.MethodByName("Chan"), tv.MethodByName("Int")
	bound := reflect.ValueOf(T{1}.Chan)
	ss := make([]chan<- int, 1)
	sv := reflect.ValueOf(ss).Index(0)
	mv := reflect.ValueOf(map[string]<-chan int{})
	key := reflect.ValueOf("k")

	bench("Call of a declared func(int)", 1000000, func() { check += int(vInt.Call(ia)[0].Int()) })
	bench("Call of a declared func(chan<- int), a chan<- int", 1000000, func() { check += int(vChan.Call(ca)[0].Int()) })
	bench("Call of a declared func(chan<- int), a chan int", 1000000, func() { check += int(vChan.Call(cb)[0].Int()) })
	bench("Call of a declared func(<-chan int), a <-chan int", 1000000, func() { check += int(vRecv.Call(ra)[0].Int()) })
	bench("Call of a func literal (chan<- int)", 1000000, func() { check += int(lit.Call(ca)[0].Int()) })
	bench("Call of a variadic func(int, ...chan int)", 1000000, func() { check += int(vVar.Call(va)[0].Int()) })
	bench("Call of a method by name, int parameter", 1000000, func() { check += int(mInt.Call(ia)[0].Int()) })
	bench("Call of a method by name, chan<- int parameter", 1000000, func() { check += int(mChan.Call(ca)[0].Int()) })
	bench("Call of a bound method value, chan<- int parameter", 1000000, func() { check += int(bound.Call(ca)[0].Int()) })
	bench("Method(i) and Call, int parameter", 1000000, func() { check += int(tv.Method(1).Call(ia)[0].Int()) })
	bench("Method(i) and Call, chan<- int parameter", 1000000, func() { check += int(tv.Method(0).Call(ca)[0].Int()) })
	bench("Method(i).Interface(), int parameter", 1000000, func() { check += tv.Method(1).Interface().(func(int) int)(1) })
	bench("Method(i).Interface(), chan<- int parameter", 1000000, func() { check += tv.Method(0).Interface().(func(chan<- int) int)(c) })
	bench("Set of a []chan<- int element", 2000000, func() { sv.Set(ca[0]) })
	bench("SetMapIndex of a map[string]<-chan int", 1000000, func() { mv.SetMapIndex(key, ra[0]) })
	fmt.Println("check", check != 0)
}
