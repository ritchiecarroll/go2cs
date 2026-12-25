package main

import "fmt"

type C struct{ n string }

func (c *C) Close() error { fmt.Println("close", c.n); return nil }
func (c C) Show()         { fmt.Println("show", c.n) }

type srv struct{ pv *C }

func (s *srv) nilpv() {
	defer func() { fmt.Println("r", recover() != nil) }()
	func() { defer s.pv.Show(); fmt.Println("body") }()
}
func main() { (&srv{}).nilpv() }
