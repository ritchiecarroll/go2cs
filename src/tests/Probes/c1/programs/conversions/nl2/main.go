package main

import "fmt"

// an underscore in the field's name, and a nest of nests
type Two struct {
	in_side struct{ X struct{ deep_er int } }
}
type Other struct {
	in_side struct{ X struct{ deep_er int } }
}

func main() {
	t := Two{}
	t.in_side.X.deep_er = 4
	o := Other(t)
	o.in_side.X.deep_er++
	fmt.Println(t, o, Two(o))
}
