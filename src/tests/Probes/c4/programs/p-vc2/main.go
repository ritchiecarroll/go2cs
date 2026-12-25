package main

import "fmt"

type Name string

const prefix = "p"

func load(e error) (n Name, err error) { n, err = prefix+"/x", e; return }

func main() {
	fmt.Println(load(nil))
}
