package main

import (
	"flag"
	"fmt"
)

type level struct{ n int }

func (l *level) String() string     { return fmt.Sprint("L", l.n) }
func (l *level) Set(s string) error { l.n = len(s); return nil }

type setting interface {
	flag.Value
	fmt.Stringer
}

func show[T setting](v T, s string) string {
	_ = v.Set(s)
	return v.String()
}

func main() { fmt.Println(show(&level{}, "abc")) }
