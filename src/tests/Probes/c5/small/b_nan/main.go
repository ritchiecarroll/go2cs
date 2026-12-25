package main

import "fmt"
import "math"

func main() {
	m := map[any]int{}
	var k any = math.NaN()
	m[k] = 1
	_, ok := m[k]
	fmt.Println(ok, len(m))
}
