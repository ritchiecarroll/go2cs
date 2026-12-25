package main

import (
	"fmt"
	"u2unexp/lib"
)

type U struct{ lib.T }

func (U) m() string { return "main.m" }

func main() { u := U{}; fmt.Println(lib.CallM(u), u.m()) }
