package lib

import "fmt"

type Name string

func Tail(label string, names ...Name) { fmt.Println(label, len(names), names) }

func Two() (Name, error) { return "l" + "ib", nil }

func Three() (n Name, s string, e Name) { return "", "s" + "t", "e" + "" }
