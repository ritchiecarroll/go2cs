package main

import "fmt"

func parse() complex128 { return 100 + 100i }

func main() {
	const s = "100"
	const want = 100 + 100i
	for range 2 {
		c := parse()
		if c != want {
			fmt.Println("bad", c, want)
		}
	}
	fmt.Println(want)
}
