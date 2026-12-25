package main

import (
	"fmt"

	"PromotedThroughExportedForeignEmbed/lib"
)

type P struct{}

func (P) Decode() string { return "P" }

type Q struct{}

func (Q) Decode() string { return "Q" }

type O struct {
	P
	Q
}
type N struct{ O }
type M struct{ N }

type S struct {
	lib.Handle
	M
}

func main() {
	s := S{lib.NewHandle("h"), M{}}
	var d lib.Decoder = s
	fmt.Println(s.Decode(), d.Decode())
}
