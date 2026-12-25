package main

import "fmt"

type C struct{ n string }

func (c *C) Close() error { fmt.Println("close", c.n); return nil }
func (c C) Show()         { fmt.Println("show", c.n) }

type emb struct{ *C }

func (e *emb) y(o *C) { defer e.Show(); e.C = o }
func (e *emb) z(o *C) { defer e.Close(); e.C = o }
func main()           { e := &emb{&C{"e1"}}; e.y(&C{"e3"}); e.z(&C{"e4"}) }
