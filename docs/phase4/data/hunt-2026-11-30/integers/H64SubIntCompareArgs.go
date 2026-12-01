package main

import "fmt"

func show(v uint8) { fmt.Println("v", v) }
func showAny(v any) { fmt.Printf("%T %v\n", v, v) }

func main() {
	var a, b uint8 = 250, 10
	show(a + b)
	showAny(a + b)
	showAny(a * b)
	if a+b < a {
		fmt.Println("wrapped")
	} else {
		fmt.Println("no wrap")
	}
	m := map[uint8]int{4: 1}
	fmt.Println(m[a+b])
	s := []int{0, 1, 2, 3, 4, 5}
	fmt.Println(s[a+b])
	var c int16 = 32000
	switch c + c {
	case -1536:
		fmt.Println("wrapped16")
	default:
		fmt.Println("other", c+c)
	}
	arr := [2]uint8{255, 1}
	fmt.Println(arr[0]+arr[1], arr[0]+1 == 0)
}
