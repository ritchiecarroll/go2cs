package main

import (
	"fmt"

	"P3QBb/in/P3QBb/only"
	"P3QBb/in/P3QBb/user"
	"P3QBb/kit"
)

func main() {
	for i, s := range user.Run() {
		fmt.Println(i, s)
	}
	b := user.Build()
	fmt.Println(only.Peek(b, user.NearBoth{}))
	fmt.Println(kit.Tag, b.Get().Who(), b.Near.V.Who())
}
