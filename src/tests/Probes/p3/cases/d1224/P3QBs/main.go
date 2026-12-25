package main

import (
	"fmt"

	"P3QBs/in/P3QBs/only"
	"P3QBs/in/P3QBs/user"
	"P3QBs/kit"
)

func main() {
	for i, s := range user.Run() {
		fmt.Println(i, s)
	}
	b := user.Build()
	fmt.Println(only.Peek(b, user.NearBoth{}))
	fmt.Println(kit.Tag, b.Get().Who(), b.Near.V.Who())
}
