package main

import "fmt"

type Runes []rune

func main() {
	fmt.Println([]rune("é" + "b"))
	fmt.Println(Runes("é" + "b"))
	fmt.Println([]byte("é" + "b"))
	var r []rune = []rune("long " +
		"line")
	fmt.Println(len(r))
}
