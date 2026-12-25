package main

import "fmt"

func main() {
	in := []map[string][]string{{"a": {"x", "y"}}}
	fmt.Println(fill1(in), fill2(in))
}
