package main

import "fmt"

type S struct{ a, b int }
type T struct{ v any }
type Slice []int
type PA4 *[4]int

const (
	Big   = 1 << 200
	Huge  = Big * Big
	Three = Big / (Big / 3)
)

func appendAny() {
	type local struct{ a int }
	x := append([]local{}, []local{{1}, {2}}...)
	fmt.Println(x)
}

func nilCase() {
	switch (*int)(nil) {
	case nil:
		fmt.Println("nil pointer")
	case any(nil):
		fmt.Println("nil interface")
	default:
		fmt.Println("default")
	}
}

func localArrayPointer() {
	type Slice []int
	type PInt4 *[4]int
	s := Slice{1, 2, 3, 4, 5}
	p := PInt4(s)
	fmt.Println(*p, &p[0] == &s[0])
}

func main() {
	fmt.Println(Three, Huge/Big/Big)
	appendAny()
	nilCase()
	localArrayPointer()
	defer print(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, "\n")
}
