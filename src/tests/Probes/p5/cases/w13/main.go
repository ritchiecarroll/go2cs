package main

import "fmt"

type Rule struct {
	Name string
	Alt  []*Rule
}

func mk(n string, r ...*Rule) *Rule { return &Rule{n, r} }

var (
	alpha  = mk("ALPHA")
	char   = mk("CHAR", alpha)
	object = mk("OBJ", char)
	core   = map[string]*Rule{"c": char, "o": object}
)

func main() { fmt.Println(core["c"].Name, char.Alt[0].Name, object.Name) }
