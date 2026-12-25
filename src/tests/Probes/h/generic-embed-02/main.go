package main

import (
	"fmt"

	"example.com/janb/lib"
	"example.com/janb/models"
)

func use(get func() []*models.Item) int { return len(get()) }

func main() {
	t := lib.New()
	fmt.Println(use(t.Branches.GetItems))
}
