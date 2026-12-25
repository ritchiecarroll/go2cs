package main

import (
	"fmt"
	"PointerCoreInline/lib"
)

type user struct{ name string }

func (u *user) Marshal() string { return u.name }

func main() { fmt.Println(lib.Values([]user{{"a"}, {"b"}}).Each()) }
