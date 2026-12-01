package main

import "fmt"

type Keyed interface {
	comparable
	Key() string
}

type user struct{ id int }

func (u user) Key() string { return fmt.Sprint("u", u.id) }

func Same[T Keyed](a, b T) string {
	if a == b {
		return "same " + a.Key()
	}
	return "diff " + a.Key() + " " + b.Key()
}

func main() {
	fmt.Println(Same(user{1}, user{1}), Same(user{1}, user{2}))
}
