package main

import "fmt"

func grow(p *[]int) { *p = append(*p, 7) }

func main() {
	var x any = []int{1}
	switch v := x.(type) {
	case []int:
		grow(&v)
		fmt.Println("noclosure", v)
	}
	var y any = 5
	switch n := y.(type) {
	case int:
		p := &n
		*p = 9
		fmt.Println("int", n)
	}
}
