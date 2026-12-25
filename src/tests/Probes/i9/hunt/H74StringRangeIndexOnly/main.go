package main

import "fmt"

func main() {
	s := "a\xffé\xe2\x82"
	for i := range s {
		fmt.Print(i, " ")
	}
	fmt.Println()
	n := 0
	for range s {
		n++
	}
	fmt.Println(n, len(s))
	for i, r := range "世\x80界" {
		fmt.Printf("%d %c %d|", i, r, r)
	}
	fmt.Println()
	var empty string
	for i, r := range empty {
		fmt.Println("never", i, r)
	}
	bs := []byte(s)
	for i, b := range bs {
		fmt.Print(i, ":", b, " ")
	}
	fmt.Println()
}
