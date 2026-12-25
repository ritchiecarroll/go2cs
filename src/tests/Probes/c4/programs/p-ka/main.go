package main

import "fmt"

type inner struct{ Mark int }
type mid struct{ inner }

func (*mid) Mark() string { return "mid" }

type over mid
type top struct{ over }

func main() {
	var x top
	x.Mark = 3
	fmt.Println(x.Mark, x.inner.Mark)
}
