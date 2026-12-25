package main

import "fmt"

type hdr struct{ a [9]int }

func id[T any](v T) T { return v }
func two[T any](a, b T) T { return b }
func kind(v any) string {
	switch v.(type) {
	case int:
		return "int"
	case int32:
		return "int32"
	}
	return "?"
}

type count int

func one(p *[9]int, sh uint, big int) {
	x := len(p)
	fmt.Printf("%T %v\n", x, x)
	x = len(p) << sh
	fmt.Println(x, len(p)<<sh, len(p)*big, -len(p)*big, len(p)*len(p)*big)
	y := len(p) << sh
	z := len(p) * 1000000000 * 10
	var a any = len(p)
	fmt.Println(y, z, kind(a), kind(len(p)), kind(id(len(p))))
	fmt.Printf("%T %T %T\n", len(p), id(len(p)), two(len(p), big))
	s := []any{len(p), cap(p)}
	fmt.Println(kind(s[0]), kind(s[1]), max(len(p), big), min(len(p), big))
	m := map[any]int{len(p): 1}
	fmt.Println(m[9], count(len(p))<<sh, uint64(len(p))<<sh, int8(len(p)), ^len(p)<<sh, float64(len(p))/2)
	f := func() int { return len(p) }
	g := func() any { return len(p) }
	fmt.Println(f()<<sh, kind(g()), len(p)/2, len(p)%4, len(p) == 9, a == len(p), a == any(big))
	n, k := len(p), cap(p)
	n <<= sh
	fmt.Println(n, k<<sh)
	q := []int{len(p) - 1, len(p) - big}
	fmt.Println(q, uint32(len(p)<<sh), (len(p)<<sh)>>sh)
	var arr [len(p)]int
	fmt.Println(len(arr))
	switch len(p) {
	case 9:
		fmt.Println("nine")
	}
	for i := len(p); i > 7; i-- {
		fmt.Printf("%T ", i)
	}
	const c = len(p) * 2
	fmt.Println(c)
	ch := make(chan any, 1)
	ch <- len(p)
	fmt.Println(kind(<-ch))
	defer fmt.Printf("%T\n", len(p))
}

func main() { one(&[9]int{}, 40, 1<<40) }
