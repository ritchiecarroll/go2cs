package main

import "fmt"

type inner struct{ Mark int }
type mid struct{ inner }

func (*mid) Mark() string { return "mid" }

type top struct{ mid }

func main() {
	var x top
	x.inner.Mark = 3
	fmt.Println(x.inner.Mark, x.Mark())
}
