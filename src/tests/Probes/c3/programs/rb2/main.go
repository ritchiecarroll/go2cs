package main

import "fmt"

type base struct{ ID int }

func (b *base) Bump() { b.ID++ }

func mk() any { return struct{ base }{base{1}} }

func main() {
	switch v := mk().(type) {
	case struct{ base }:
		v.Bump()
		fmt.Println(v.ID)
	}
}
