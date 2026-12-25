package main

import "fmt"

type Name string

const prefix = "p"

func load(e error) (Name, error) { return prefix + "/x", e }
func one() Name                  { return "a" + "b" }

func main() {
	fmt.Println(load(nil))
	fmt.Println(one())
	x, y := Name("q"), 1
	x, y = "a"+"b", 2
	fmt.Println(x, y)
}
