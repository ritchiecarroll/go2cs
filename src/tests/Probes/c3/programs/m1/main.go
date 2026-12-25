package main

import "fmt"

func main() {
	for i, r := range "héllo"[1:] {
		fmt.Print(i, ":", string(r), " ")
	}
	fmt.Println()
}
