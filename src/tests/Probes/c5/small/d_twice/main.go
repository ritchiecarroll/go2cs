package main

import "fmt"

type C struct{ n string }

func (c *C) Close() error { fmt.Println("close", c.n); return nil }
func (c C) Show()         { fmt.Println("show", c.n) }

type closer interface{ Close() error }
type in struct{ closer }
type mid struct{ in }
type srv struct{ mid }

func (s *srv) twice(o closer) { defer s.Close(); s.closer = o }
func main()                   { s := &srv{mid{in{&C{"i1"}}}}; s.twice(&C{"i2"}) }
