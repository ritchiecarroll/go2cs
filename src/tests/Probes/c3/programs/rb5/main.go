package main

import "fmt"

func leaf() any {
	return struct {
		Val  int
		Next *struct{ Val int }
	}{Val: 1}
}

func main() {
	v, ok := leaf().(struct {
		Val  int
		Next *struct{ Val int }
	})
	fmt.Println(v.Val, v.Next == nil, ok)
}
