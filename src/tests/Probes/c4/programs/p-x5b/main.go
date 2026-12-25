package main

import "fmt"

func fb() any { return map[string]struct{ X int }{"a": {1}} }

func main() {
	_, ok2 := fb().(map[string]struct{ X int })
	fmt.Println(ok2)
}
