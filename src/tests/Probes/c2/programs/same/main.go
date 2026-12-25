package main

import (
	"fmt"

	"example/same/log/gelf"
)

func main() {
	l, err := gelf.New("a")
	fmt.Println(l.Log("x"), err, gelf.Level, gelf.Default.Write("d"), gelf.Pack(2))
	w, _ := gelf.NewTCPWriter("b")
	w.Write("y")
	fmt.Println(gelf.Uncompressed)
	fmt.Println(gelf.Modes(1))
}
