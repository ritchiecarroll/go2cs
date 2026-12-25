package main

import "fmt"

type Name string

func main() {
	n := Name("a")
	fmt.Println(n+"\xff" == "a\xff", n+`x
  y`)
}
