package main

import (
	"bytes"
	"example.com/vd/sort"
)

type config struct{ N int }
type Registry struct {
	*bytes.Buffer
	config
	*sort.Registry
}

func main() { println(Registry{}.Buffer == nil) }
