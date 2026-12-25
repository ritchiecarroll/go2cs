package lib

import "fmt"

type counter struct{ n int }

func (c *counter) Bump() { c.n++; fmt.Println("bump", c.n) }

type In struct{ *counter }

func NewIn() *In { return &In{&counter{}} }

// Point is exported, below the unexported value hop mid.
type Point struct{ X int }

func (p *Point) Show() { fmt.Println("show", p.X) }

type mid struct{ Point }

// PV: pointer embed of an unexported struct holding a value Point.
type PV struct{ *mid }

func NewPV(x int) *PV { return &PV{&mid{Point{x}}} }

func (p *PV) Repoint(x int) { p.mid = &mid{Point{x}} }

// VV: value embed of an unexported struct holding a value Point (no pointer embed).
type VV struct{ mid }

type Mid struct{ Point }

type link2 struct{ *Mid }

// Chain2 reaches the exported pointer embed Mid past the unexported value hop link2.
type Chain2 struct{ link2 }

func NewChain2(x int) *Chain2 { return &Chain2{link2{&Mid{Point{x}}}} }

func (c *Chain2) Repoint(x int) { c.Mid = &Mid{Point{x}} }
