package main

import "example.com/mc/lib"

func main() {
	x := lib.Make()
	println(x.Get(), x.Err() == nil)
}
