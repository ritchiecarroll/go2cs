package main

import "fmt"

type Name string

func load(e error) (Name, error) { return "a" + "b", e }

func main() {
	fmt.Println(load(nil))
}
