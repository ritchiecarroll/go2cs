package main

import "fmt"

type inner struct{ Mark int }
type mid struct{ inner }

func (*mid) Mark() string { return "mid" }

type base struct{ mid }
type over struct{ base }
type top struct{ over }

func main() {
	var x top
	x.inner.Mark = 3
	fmt.Println(x.inner.Mark, x.Mark())
}
