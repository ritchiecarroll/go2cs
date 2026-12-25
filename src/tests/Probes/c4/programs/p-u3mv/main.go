package main

import (
	"fmt"
	"u3mv/lib"
)

type h struct{ *lib.In }

func main() { p := h{lib.New()}; read := p.Read; fmt.Println(read()) }
