// Package base declares what the generic structs of the other packages embed.
package base

import "fmt"

type Tag struct{ S string }

func (t Tag) Name() string { return "tag " + t.S }

type PTag struct{ S string }

func (t *PTag) Name() string { t.S += "."; return "ptag " + t.S }

type G[E any] struct{ V E }

func (g G[E]) Name() string { return fmt.Sprintf("g %T", g.V) }

type PG[E any] struct{ V E }

func (g *PG[E]) Name() string { return fmt.Sprintf("pg %T", g.V) }

type Namer interface{ Name() string }
type Deep struct{ Tag }
type Num int

func (n Num) Name() string { return fmt.Sprint("num ", int(n)) }

type hid interface{ Name() string }
type Hid struct{ hid }
type low struct{ s string }

func (l low) Name() string { return "low " + l.s }

type Low struct{ low }
type PLow struct{ *low }
type Text string

func (t Text) Name() string { return string(t) }
func NewHid(s string) Hid   { return Hid{Text(s)} }
func NewLow(s string) Low   { return Low{low{s}} }
func NewPLow(s string) PLow { return PLow{&low{s}} }
