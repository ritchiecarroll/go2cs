package main

import (
	"fmt"

	"example.com/genint2/lib"
)

type user struct{}

func main() {
	a := lib.ID[user](5)
	b := a.Next()
	fmt.Println(a, b, a < b, b-a, int(b)*2)
	seen := map[lib.ID[user]]bool{a: true}
	fmt.Println(seen[a], seen[b])
	k := lib.Key[int, string]("x")
	var s fmt.Stringer = k
	fmt.Println(s.String(), k+"y", len(k))
	fmt.Println(lib.Grow[int8](3, 4))
	var c lib.Code[user] = 1
	c.Bump()
	fmt.Println(c, c.String())
	var st fmt.Stringer = &c
	fmt.Println(st)
	fmt.Printf("%T %T %v\n", a, k, c)
}
