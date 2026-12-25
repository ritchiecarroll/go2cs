package main

import "fmt"

type sayer interface{ Say() int }

func local() {
	defer func() { fmt.Println("recovered", recover() != nil) }()
	var s sayer
	defer s.Say()
	fmt.Println("past the defer")
}

func main() { local() }
