package main

import (
	"fmt"
	"w5/lib"
)

type WN struct{ lib.Near }
type A struct {
	lib.Far
	WN
}
type D A

type WG[T any] struct {
	lib.Near
	v T
}
type AG struct {
	lib.Far
	WG[int]
}

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("D", D{}, D{}.Decode())
	p("&D", &D{}, "")
	p("AG", AG{}, AG{}.Decode())
	func() {
		type loc struct {
			lib.Far
			WN
		}
		p("loc", loc{}, loc{}.Decode())
		p("anon", struct {
			lib.Far
			WN
		}{}, "")
	}()
}
