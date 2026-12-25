package main

import "fmt"

type Int = int
type A = struct{ int }
type B = struct{ Int }

func named() (bad bool) {
	defer func() { recover() }()
	var p *int
	bad, _ = true, *p
	return
}
func result() (bool, int) {
	defer func() { recover() }()
	var p *int
	return true, *p
}
func blank() (_ bool, _ int) {
	defer func() { recover() }()
	var p *int
	return true, *p
}
func namedResult() (n int, err error) {
	defer func() {
		if recover() != nil {
			fmt.Print("n is ", n, "; ")
		}
	}()
	var p *int
	return 7, fmt.Errorf("%d", *p)
}
func index(s []int, i int) (n, v int) {
	defer func() { recover() }()
	return 7, s[i]
}
func call() (n, v int) {
	defer func() { recover() }()
	return 7, func() int { panic(1) }()
}
func one(p *int) (a, b, c int) {
	defer func() { recover() }()
	a, b, c = 1, 2, 3
	return 4, *p, 6
}
func compare(name string, x, y any) {
	m := map[any]int{x: 1}
	m[y]++
	fmt.Printf("%s %v %T %T %d\n", name, x == y, x, y, len(m))
}
func main() {
	fmt.Println(named())
	fmt.Println(result())
	fmt.Println(blank())
	fmt.Println(namedResult())
	fmt.Println(index(nil, 3))
	fmt.Println(call())
	fmt.Println(one(nil))
	compare("alias", A{}, B{})
	compare("alias ptr", (*A)(nil), (*B)(nil))
	{
		type C = int32
		type D = uint32
		var x, y any = struct{ C }{}, struct{ D }{}
		compare("differ", x, y)
	}
	var x, y any
	{
		type C = int32
		x = struct{ C }{}
	}
	{
		type C = uint32
		y = struct{ C }{}
	}
	compare("same name", x, y)
	compare("fields", struct{ A int }{}, struct{ B int }{})
	compare("embedded", struct{ int }{}, struct{ int int }{})
	_, ok := any(A{}).(B)
	fmt.Println("assert", ok)
}
