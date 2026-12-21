package main

import "fmt"

type Sizer interface {
	Len() int
}

func main() {
	var t Table
	t.Add("a")
	t.Add("b")

	var s Sizer = t
	fmt.Println(s.Len(), t.Rows)
}
