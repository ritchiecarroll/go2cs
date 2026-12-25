package lib

import "fmt"

type A struct{ Name string }

func (a A) Info(msg string, kv ...any) { fmt.Println(a.Name, msg, kv) }
