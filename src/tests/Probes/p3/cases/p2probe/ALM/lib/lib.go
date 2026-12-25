// P3 probe library for the AL2 seat read.
package lib

import "fmt"

type Tally struct{ total int }

func (t *Tally) Plus(n int) int { t.total += n; return t.total }

func (t Tally) Total() int { return t.total }

func (t Tally) Show() { fmt.Println("show", t.total) }

type link struct{ *Tally }

type Chain struct{ link }

func NewChain() *Chain { return &Chain{link{&Tally{}}} }

func NilChain() *Chain { return &Chain{} }

// A pointer hop that is unexported, then a value field.
type link2 struct{ Tally }

type Chain2 struct{ *link2 }

func NewChain2() *Chain2 { return &Chain2{&link2{}} }

// A receiver that holds an array.
type Grid struct{ Cells [2]int }

func (g *Grid) Set(i, v int) { g.Cells[i] = v }

func (g Grid) Sum() int { return g.Cells[0] + g.Cells[1] }

type glink struct{ *Grid }

type GridChain struct{ glink }

func NewGridChain() *GridChain { return &GridChain{glink{&Grid{}}} }

// A skipped hop, then a walk that stops at Mid.
type inner struct{ n int }

func (i inner) N() int { return i.n }

func (i *inner) Inc() { i.n++ }

type Mid struct{ inner }

type link4 struct{ *Mid }

type Mix struct{ link4 }

func NewMix() *Mix { return &Mix{link4{&Mid{}}} }

// Class B: the pointer hop itself is unexported.
type counter struct{ n int }

func (c *counter) Bump() int { c.n++; return c.n }

func (c counter) Read() int { return c.n }

func (c counter) Show() { fmt.Println("show", c.n) }

type PtrIn struct{ *counter }

func NewPtrIn() *PtrIn { return &PtrIn{&counter{}} }

// Two unexported hops before the exported pointer.
type outerLink struct{ link }

type Deep2 struct{ outerLink }

func NewDeep2() *Deep2 { return &Deep2{outerLink{link{&Tally{}}}} }

func (g Grid) Print() { fmt.Println("grid", g.Cells[0], g.Cells[1]) }

// The same pointer path with every hop exported.
type OpenGrid struct{ *Grid }

func NewOpenGrid() *OpenGrid { return &OpenGrid{&Grid{}} }

// A skipped hop, an exported pointer embed, then an unexported pointer embed.
type inner2 struct{ n int }

func (i inner2) N() int { return i.n }

func (i *inner2) Inc() { i.n++ }

type Mid2 struct{ *inner2 }

type link5 struct{ *Mid2 }

type Mix2 struct{ link5 }

func NewMix2() *Mix2 { return &Mix2{link5{&Mid2{&inner2{}}}} }
