package main

import (
	"fmt"

	"piw/lib"
	"piw/mid"
)

type D struct { mid.OwnF; lib.Full }

func main() {
	v := lib.V{Name: "v"}
	fmt.Println("D", lib.Find(&D{Full: v}))
	fmt.Println("D", lib.Find(&D{mid.OwnF{Full: v}, v}))
}
