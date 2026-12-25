package main

import (
	"fmt"

	"ProbeForeignClosedTwo/vallib"
)

// TWO instantiations of one foreign generic struct to ONE foreign interface whose method names a
// type parameter: the closed route, from the importing package.

func main() {
	var a vallib.Firster = vallib.Pair[vallib.Point, int]{Key: vallib.Point{X: 1, Y: 2}, Val: 7}
	var b vallib.Firster = vallib.Pair[vallib.Point, string]{Key: vallib.Point{X: 3, Y: 4}, Val: "s"}
	fmt.Println("int", a.First().X, a.First().Y)
	fmt.Println("string", b.First().X, b.First().Y)
}
