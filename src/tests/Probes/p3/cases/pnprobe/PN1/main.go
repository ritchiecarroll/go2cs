package main

import (
	"fmt"

	"P3PN1/cmd/tool/inner/deep"
	"P3PN1/cmd/tool/pub"
)

func main() {
	fmt.Println(pub.Name(), pub.Sum(2, 3), deep.Level())
	var t pub.Tally
	t.Add(4)
	fmt.Println(t.Total(), deep.Wrap(t))
}
