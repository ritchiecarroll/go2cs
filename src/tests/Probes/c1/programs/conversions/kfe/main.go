package main

import (
	"fmt"

	"kfe/lib"
	"kfe/other"
)

type Mine lib.Press
type Deep Mine
type Own struct {
	Code int
	Text string
}

func main() {
	m := Mine{Code: 1, Text: "m"}
	fmt.Println(lib.Release(m), lib.Press(m), lib.Key(m), lib.Long(m))
	d := Deep(m)
	d.Text = "d"
	fmt.Println(lib.Release(d), lib.Long(d), lib.Press(d), other.Event(d), m.Text)
	fmt.Println(Mine(lib.Release{Code: 2, Text: "r"}).Text, Deep(lib.Long{Code: 3, Text: "l"}).Text, Mine(lib.Key{Code: 4, Text: "k"}).Code)
	o := Own{5, "own"}
	fmt.Println(lib.Release(o), lib.Long(o), Own(lib.Long{Code: 6, Text: "x"}), other.Event(o), Own(m), Mine(o).Text)
	more()
}
