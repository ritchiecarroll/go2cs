package main

import "fmt"

func main() {
	m := []map[string][2]int{{}}
	t := [2]int{1, 2}
	m[0]["a"] = t
	t[0] = 9
	fmt.Println(m[0]["a"])
}
