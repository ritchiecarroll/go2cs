package main

import "fmt"

type Nm string

func f(a int, s Nm)   { fmt.Println(a, s) }
func g(a int, s ...Nm) { fmt.Println(a, s) }

func main() {
	defer f(1, "a"+"b")
	defer f(2, "a")
	defer g(3, "a", "a"+"b", `r`)
}
