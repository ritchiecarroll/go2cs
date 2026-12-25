package main

import "example.com/q1/lib"

type PrivateKey lib.Key

func main() {
	k := new(PrivateKey)
	println(k != nil)
}
