package main

import "fmt"

func main() {
	defer fmt.Println("end")
	defer println()
	defer print()
}
