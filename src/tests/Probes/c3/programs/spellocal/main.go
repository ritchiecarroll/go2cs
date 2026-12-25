package main

import "fmt"

type a struct{}

type b struct{}

func (a) rows() any {
	type t struct{ A int }
	x := []struct {
		t
		V interface{}
	}{{t{1}, 2}}
	var y any = x
	_, ok := y.([]struct {
		t
		V any
	})
	return fmt.Sprintf("%+v %v", x, ok)
}

func (b) rows() any {
	type t struct{ B string }
	x := []struct {
		t
		V any
	}{{t{"s"}, 3}}
	var y any = x
	_, ok := y.([]struct {
		t
		V interface{}
	})
	return fmt.Sprintf("%+v %v", x, ok)
}

func one() any { return []struct{ V interface{} }{{1}} }

func main() {
	_, ok := one().([]struct{ V any })
	fmt.Println(a{}.rows(), b{}.rows(), ok)
}
