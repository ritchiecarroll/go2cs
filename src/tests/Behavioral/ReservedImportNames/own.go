package main

import (
	"fmt"

	"ReservedImportNames/slice"
)

func own(n int) {
	items := []*slice.Item{slice.New(n), {N: n + 1}}
	items = append(items, &slice.Item{N: n + 2})
	fmt.Println(len(items), items[1].N, items[2].N, items[1:][0].N)
}
