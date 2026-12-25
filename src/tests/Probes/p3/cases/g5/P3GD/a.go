package main

import (
	"fmt"

	"P3GD/one/stats"
)

func counter() fmt.Stringer { return stats.Counter{N: 7} }

func main() {
	fmt.Println(counter(), stats.Shared{S: "one"})
	second()
	third()
}
