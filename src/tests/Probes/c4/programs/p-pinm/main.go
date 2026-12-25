package main

import (
	"pinm/lib"
	"pinm/mid"
)

type mixed struct {
	mid.Own
	lib.Sealed
}

func main() {
	m := mixed{mid.Own{}, lib.V{Name: "v"}}
	println(mid.Use(m.Own), lib.Find(m), lib.Find(&m))
}
