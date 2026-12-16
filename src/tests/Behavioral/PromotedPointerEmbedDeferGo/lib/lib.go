package lib

import "fmt"

// Counter's methods have pointer receivers; a struct of another package embeds *Counter.
type Counter struct{ N int }

func (c *Counter) Add(d int) { c.N += d }

func (c *Counter) Report(out chan<- int) { out <- c.N }

// Tally is reached past Chain's unexported embed link, which Go promotes it through.
type Tally struct{ N int }

func (t *Tally) Plus(d int) { t.N += d }

type link struct{ *Tally }

type Chain struct{ link }

func NewChain(n int) *Chain { return &Chain{link{&Tally{N: n}}} }

// Swap replaces the Tally the chain points at.
func (c *Chain) Swap() { c.Tally = &Tally{N: 100} }

// Spot is an exported value embed below the exported pointer embed Frame, which Panel reaches past its unexported
// value hop rim: Panel -> rim -> *Frame -> Spot, with Say on *Spot.
type Spot struct{ N int }

func (s *Spot) Say() { fmt.Println("say", s.N) }

type Frame struct{ Spot }

type rim struct{ *Frame }

type Panel struct{ rim }

func NewPanel(n int) *Panel { return &Panel{rim{&Frame{Spot{n}}}} }

// Reframe replaces the Frame the panel points at.
func (p *Panel) Reframe(n int) { p.Frame = &Frame{Spot{n}} }
