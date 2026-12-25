package main

import "fmt"

func main() {
	const c = 1.0 << 3
	var i int = 1.0 << 3
	fmt.Println(c, i, 1.0<<3)
}
