package main

import "fmt"

func main() {
	defer func() int { fmt.Println("d"); return 1 }()
	fmt.Println("m")
}
