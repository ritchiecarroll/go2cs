package main

import "fmt"

type G [2]int

func get[T any](v any) (t T, ok bool) { t, ok = v.(T); return }

func main() {
	var v any = [3]int{1, 2, 3}
	a, ok := v.([4]int)
	fmt.Println("commaok", a, len(a), ok)
	_, ok = v.([3]int)
	fmt.Println("right", ok)
	if x, ok := v.([2]int); ok {
		fmt.Println("took [2]int", x, len(x))
	}
	b, ok := get[[2]int](v)
	fmt.Println("generic", b, ok)
	_, ok = v.(G)
	fmt.Println("defined", ok)
	m := map[string]any{"id": [16]byte{1}, "sum": [32]byte{2}}
	for _, k := range []string{"id", "sum"} {
		_, is16 := m[k].([16]byte)
		_, is32 := m[k].([32]byte)
		fmt.Println(k, is16, is32)
	}
	var s any = struct{ h [2]int }{}
	_, ok = s.(struct{ h [3]int })
	fmt.Println("struct", ok)
	var z any = [0]int{}
	_, ok = z.([5]int)
	fmt.Println("zero", ok)
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		q := v.([4]int)
		fmt.Println("no panic", q, len(q))
	}()
}
