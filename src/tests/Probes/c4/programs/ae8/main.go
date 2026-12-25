package main

import "fmt"

var counts = map[string]int{"a": 1}

func main() {
	v := append([]func(ss ...string){func(ss ...string) {}}, func(ss ...string) { fmt.Println(len(ss)) })
	fmt.Printf("%T\n", v)
}
