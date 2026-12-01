package main

import "fmt"

type Keyer interface{ Key() string }

type user struct {
	id   int
	name string
}

func (u user) Key() string { return fmt.Sprintf("%s#%d", u.name, u.id) }

func Keys[T Keyer](xs []T) []string {
	var r []string
	for _, x := range xs {
		r = append(r, x.Key())
	}
	return r
}

func main() {
	fmt.Println(Keys([]user{{1, "a"}, {2, "b"}}))
}
