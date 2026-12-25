package main

import "fmt"

type I interface{ Foo() }
type X struct{}

func catch(n string, f func()) (err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		err = r.(error)
		fmt.Println(n, r.(error).Error())
	}()
	f()
	return nil
}

func main() {
	var i any = X{}
	var m map[string]int
	z := 0
	fmt.Println(catch("assert", func() { _ = i.(I) }))
	fmt.Println(catch("concrete", func() { _ = i.(int) }))
	fmt.Println(catch("nil map", func() { m["a"] = 1 }))
	fmt.Println(catch("div", func() { fmt.Println(1 / z) }))
	fmt.Println(catch("error", func() { panic(fmt.Errorf("e")) }))
}
