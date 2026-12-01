package main

import (
	"errors"
	"fmt"
)

type V struct{ X int }

func (v V) String() string { return fmt.Sprint("V", v.X) }

type Named map[string][]int

func main() {
	fmt.Printf("%v %s %d\n", [2]V{{1}, {2}}, []V{{3}}, []V{{4}})
	errs := []error{errors.New("a"), nil}
	fmt.Printf("%v %s\n", errs, errs)
	fmt.Printf("%d %x %q %X\n", []int{10, 255}, []string{"hi", "z"}, []string{"a\"b", "\xff"}, []int{255})
	fmt.Printf("%v %s\n", [][]byte{[]byte("ab"), nil}, [][]byte{[]byte("ab")})
	fmt.Printf("%#v\n", Named{"k": {1}})
	fmt.Printf("%#v\n", struct {
		V
		N []string
	}{V{1}, nil})
	fmt.Printf("%#v %#v %#v %#v\n", 1e6, 1e21, float32(2.5), -0.0)
	fmt.Printf("%v\n", map[string][]map[int]string{"a": {{2: "b", 1: "a"}}})
	fmt.Printf("%+v %v\n", []*V{nil}, struct{ P *V }{})
	w := fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", errors.New("root")))
	fmt.Printf("%v|%s|%q\n", w, w, w)
}
