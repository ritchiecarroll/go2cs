package main

import "fmt"

type error interface{ Fail() string }

type bad struct{ n int }

func (b bad) Fail() string { return fmt.Sprint("bad ", b.n) }

func get(n int) error {
	if n == 0 {
		return nil
	}
	return bad{n}
}

func main() { fmt.Println(get(0) == nil, get(2).Fail()) }
