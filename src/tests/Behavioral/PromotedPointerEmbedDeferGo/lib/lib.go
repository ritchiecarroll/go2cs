package lib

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
