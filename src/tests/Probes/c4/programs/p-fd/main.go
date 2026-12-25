package main

import "fmt"

type inner struct{ Mark int }
type mid struct{ inner }

func (*mid) Mark() string { return "mid" }

type base struct{ mid }
type over base


func main() {
	var x over
	x.inner.Mark = 3
	fmt.Println(x.inner.Mark, x.Mark())
}
