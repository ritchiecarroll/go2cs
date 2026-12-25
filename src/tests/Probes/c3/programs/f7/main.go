package main

import "fmt"

func main() {
	var v any = [][2]int{{1, 2}}
	switch v.(type) {
	case [][3]int:
		fmt.Println("rows of 3")
	case [][2]int:
		fmt.Println("rows of 2")
	}
}
