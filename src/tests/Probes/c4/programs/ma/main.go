package main

import "example.com/ma/app"

func main() {
	var c app.Cache = app.C{N: 3}
	println(c.Len(), c.Close() == nil)
}
