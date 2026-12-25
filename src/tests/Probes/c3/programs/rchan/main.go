package main

import (
	"fmt"
	"reflect"
)

type feed chan [2]int

func main() {
	c := make(chan [2]int, 1)
	c <- [2]int{1, 2}
	r := reflect.ValueOf(c)
	z, _ := r.Recv()
	fmt.Println(z.Type(), z.Type().Len(), r.Type(), r.Type().Elem().Len())
	close(c)
	z, _ = r.Recv()
	fmt.Println(z.Type(), z.IsZero(), z.Interface() == any([2]int{}))
	m := reflect.MakeChan(reflect.TypeOf(c), 1)
	fmt.Println(m.Type(), m.Type() == r.Type(), m.Type().Elem().Len())
	f := reflect.MakeChan(reflect.TypeOf(feed(nil)), 1)
	fmt.Println(f.Type(), f.Type().Elem())
	f.Close()
	z, _ = f.Recv()
	fmt.Println(z.Type(), z.Len())
	fmt.Println(<-f.Interface().(feed))
	mm := reflect.MakeChan(reflect.TypeOf((chan map[[2]int]string)(nil)), 1)
	fmt.Println(mm.Type())
	s := reflect.MakeChan(reflect.TypeOf((chan [][2]int)(nil)), 1)
	fmt.Println(s.Type())
	s.Close()
	z, _ = s.Recv()
	fmt.Println(z.IsNil(), z.Type())
	g := make(chan (chan [2]int))
	close(g)
	fmt.Println(<-g == nil)
	z, _ = reflect.ValueOf(g).Recv()
	fmt.Println(z.IsNil(), z.Type())
}
