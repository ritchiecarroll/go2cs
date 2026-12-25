package main

import "fmt"

type ID [16]byte
type H [4]byte

func main() {
	var v any = [2]int{1, 2}
	func() {
		defer func() { fmt.Println("1", recover()) }()
		x := v.([3]int)
		fmt.Println("no panic", x, len(x))
	}()
	if k, ok := v.([32]int); ok {
		fmt.Println("2", len(k))
	}
	x, ok := v.([2]int)
	fmt.Println("3", x, ok)
	var s any = [][2]int{{1, 2}}
	_, ok = s.([][3]int)
	fmt.Println("4", ok)
	var m any = map[string][2]int{}
	_, ok = m.(map[string][3]int)
	fmt.Println("5", ok)
	var p any = &[2]int{}
	_, ok = p.(*[3]int)
	fmt.Println("6", ok)
	var b any = ID{}
	_, ok = b.(H)
	_, ok2 := b.([16]byte)
	fmt.Println("7", ok, ok2)
	var c any = make(chan [2]int)
	_, ok = c.(chan [3]int)
	fmt.Println("8", ok)
	var f any = func([2]int) {}
	_, ok = f.(func([3]int))
	fmt.Println("11", ok)
	var h any = [64]byte{}
	if _, ok := h.([32]byte); ok {
		fmt.Println("12 sha256")
	} else {
		fmt.Println("12 sha512")
	}
	var n any = [2][3]int{}
	_, ok = n.([3][2]int)
	_, ok2 = n.([2][2]int)
	fmt.Println("13", ok, ok2)
	fmt.Println("14", any([2]int{}) == any([3]int{}), any([0]int{}) == any([1]int{}))
	switch n.(type) {
	case [2][2]int:
		fmt.Println("15 wrong")
	case [2][3]int:
		fmt.Println("15 right")
	}
	switch p.(type) {
	case *[3]int:
		fmt.Println("16 wrong")
	default:
		fmt.Println("16 right")
	}
	switch s.(type) {
	case [][3]int:
		fmt.Println("17 wrong")
	default:
		fmt.Println("17 right")
	}
}
