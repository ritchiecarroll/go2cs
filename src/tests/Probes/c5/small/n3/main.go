package main

import "fmt"

const (
	norm = 1 << iota
	html
)

type esc struct {
	name string
	t    *int
}

var x = 5
var tbl = [...]esc{
	0:           {name: "none"},
	html:        {name: "html", t: &x},
	html | norm: {name: "both"},
}
var sl = []string{html | norm: "both", html: "h"}

func main() { fmt.Println(len(tbl), tbl[html|norm].name, tbl[html].name, len(sl)) }
