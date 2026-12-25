package main

import (
	"example/mvp/lib"
	"fmt"
)

type c1 struct{ lib.Chain2 }

type c2 struct{ *lib.Chain2 }

func one() {
	x := c1{*lib.NewChain2(1)}
	defer x.Show()
	x.Repoint(2)
}

func two() {
	x := c2{lib.NewChain2(1)}
	defer x.Show()
	x.Repoint(2)
}

func mv() {
	x := c2{lib.NewChain2(1)}
	f := x.Show
	x.Repoint(2)
	f()
}

func main() {
	one()
	two()
	mv()
	fmt.Println("done")
}
