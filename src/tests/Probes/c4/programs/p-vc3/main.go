package main

import "fmt"

type Name string
type Level int

func load(e error) (Name, error) { return "ab", e }
func two(b bool) (Name, Level, string) {
	if b {
		return ("c"), 1 + 2, "a" + "b"
	}
	return "", 0, ""
}

func main() {
	fmt.Println(load(nil))
	fmt.Println(two(true))
}
