package main

import "fmt"

// two nested unnamed structs side by side
type Two struct {
	In  struct{ X int }
	Out struct{ Y string }
}
type Other struct {
	In  struct{ X int }
	Out struct{ Y string }
}

func main() {
	t := Two{}
	t.In.X, t.Out.Y = 3, "o"
	o := Other(t)
	o.In.X++
	fmt.Println(t, o, Two(o))
}
