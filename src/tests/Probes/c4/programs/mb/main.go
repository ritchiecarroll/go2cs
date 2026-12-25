package main

import "example.com/mb/lib"

func main() {
	x := lib.Make()
	println(x.Get(), x.Join("a", "b"))
}
