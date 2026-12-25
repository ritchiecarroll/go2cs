package lib

type counter struct{ n int }

func (c counter) Read() int { return c.n }
func (c *counter) Inc()     { c.n++ }

// In reaches counter through an unexported pointer embed.
type In struct{ *counter }

func NewIn() In { return In{&counter{n: 5}} }

type Tally struct{ total int }

func (t Tally) Total() int    { return t.total }
func (t *Tally) Plus(n int)   { t.total += n }
func (t Tally) Add(n int) int { return t.total + n }

type link struct{ Tally }

// Chain reaches the exported Tally past an unexported value hop.
type Chain struct{ *link }

func NewChain() *Chain { return &Chain{&link{}} }
