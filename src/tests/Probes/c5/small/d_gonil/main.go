package main

import "fmt"

type closer interface{ Close() error }

func f(c closer) {
	defer func() { fmt.Println("r", recover() != nil) }()
	go c.Close()
	fmt.Println("ran")
}
func main() { f(nil) }
