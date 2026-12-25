package main

import "fmt"

var gm = 5

func main() {
	pm := &gm
	if len("abc"[*pm-4:]) > 0 {
		gm := 7
		fmt.Println(gm)
	}
	fmt.Println(*pm)
}
