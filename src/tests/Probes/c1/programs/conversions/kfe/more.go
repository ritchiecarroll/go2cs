package main

import (
	"fmt"

	"kfe/lib"
)

type Mine2 lib.Press
type Third lib.Release
type Inner struct{ lib.Press }

func more() {
	m := Mine{Code: 1, Text: "m"}
	fmt.Println(Mine2(m).Text, Third(m).Text, Deep(Mine2(m)).Code, Mine(Third(m)) == m)
	fmt.Println(Own(Deep(m)), Deep(Own{7, "o"}).Text, Mine(Own{8, "p"}).Code)
}
