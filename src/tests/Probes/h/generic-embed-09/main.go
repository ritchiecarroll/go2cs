package main

import (
	"fmt"

	"example.com/witval/lib"
	"example.com/witval/models"
)

type ctx interface{ Tree() *lib.Tree }

type own struct{ t *lib.Tree }

func (o *own) Tree() *lib.Tree { return o.t }

func use(get func() []*models.Item) int { return len(get()) }

func count[T any](list []T, f func(T) bool) int {
	n := 0
	for _, v := range list {
		if f(v) {
			n++
		}
	}
	return n
}

func main() {
	var c ctx = &own{lib.New()}
	fmt.Println(count(c.Tree().Branches.GetItems(), func(i *models.Item) bool { return i.Name == "a" }))
	fmt.Println(use(c.Tree().Branches.GetItems))
}
