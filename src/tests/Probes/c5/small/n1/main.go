package main

import "fmt"

type opt int

const (
	html opt = 1 << iota
	norm
)

var tbl = [...]string{
	0:           "none",
	html:        "html",
	html | norm: "both",
}

var sl = []string{html | norm: "both", html: "h"}

func main() { fmt.Println(len(tbl), tbl[html|norm], tbl[html], len(sl), sl) }
