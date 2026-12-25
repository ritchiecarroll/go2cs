package main

import "fmt"

type C struct{ n string }

func (c *C) Close() error { fmt.Println("close", c.n); return nil }

type closer interface{ Close() error }
type srv struct {
	conn closer
	p    *C
	v    C
}

func (c C) Show()         { fmt.Println("show", c.n) }
func (s *srv) a(o closer) { defer s.conn.Close(); s.conn = o }
func (s *srv) b(o *C)     { defer s.p.Close(); s.p = o }
func (s *srv) c()         { defer s.v.Show(); s.v.n = "new" }
func main()               { s := &srv{&C{"i1"}, &C{"p1"}, C{"v1"}}; s.a(&C{"i2"}); s.b(&C{"p2"}); s.c() }
