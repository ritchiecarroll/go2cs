package main

import "fmt"

type AnonStruct interface{ M(struct{ X int }) }

type a struct{}

func (a) M(v struct{ X int }) { fmt.Println("M", v.X) }

func main() {
	var i AnonStruct = a{}
	i.M(struct{ X int }{1})
}
