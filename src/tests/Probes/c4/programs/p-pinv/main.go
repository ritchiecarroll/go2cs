package main

import (
	"fmt"

	"pinv/lib"
	"pinv/mid"
)

type A struct { mid.Own; lib.Sealed }
type B struct { mid.OwnS; lib.Sealed }
type C struct { mid.Own; lib.Full }
type D struct { mid.OwnF; lib.Full }
type E struct { mid.OwnP; lib.Full }
type A2 struct { mid.Own; lib.Sealed }
type B2 struct { mid.OwnS; lib.Sealed }
type C2 struct { mid.Own; lib.Full }
type D2 struct { mid.OwnF; lib.Full }
type F struct { mid.Own; lib.V }

func main() {
	v := lib.V{Name: "v"}
	fmt.Println("A", lib.Find(&A{Sealed: v}))
	fmt.Println("B", lib.Find(&B{Sealed: v}))
	fmt.Println("C", lib.Find(&C{Full: v}))
	fmt.Println("D", lib.Find(&D{Full: v}))
	fmt.Println("E", lib.Find(&E{Full: v}))
	fmt.Println("F", lib.Find(&F{V: v}), lib.Find(F{V: v}))
	fmt.Println("A2", lib.Find(A2{Sealed: v}), lib.Find(&A2{Sealed: v}))
	fmt.Println("B2", lib.Find(B2{Sealed: v}), lib.Find(&B2{Sealed: v}))
	fmt.Println("C2", lib.Find(C2{Full: v}), lib.Find(&C2{Full: v}))
	fmt.Println("D2", lib.Find(D2{Full: v}), lib.Find(&D2{Full: v}))
	fmt.Println(mid.Ask(&D{Full: v}), mid.Ask(D2{Full: v}), mid.Ask(&C{Full: v}))
}
