package main

import (
	"fmt"
	"slices"
)

func main() {
	v := []any{1, "z"}
	fmt.Println(slices.Contains(v, "z"), slices.Index(v, any(1)))
}
