package lib

type counter struct{ n int }

func (c *counter) Inc()               { c.n++ }
func (c *counter) Add(d int)          { c.n += d }
func (c *counter) N() int             { return c.n }
func (c *counter) IncR() int          { c.n++; return c.n }
func (c *counter) Send(ch chan<- int) { ch <- c.n }

// PtrIn embeds its unexported embed by pointer.
type PtrIn struct{ *counter }

func NewPtrIn() *PtrIn { return &PtrIn{&counter{}} }

// Reset replaces the counter.
func (p *PtrIn) Reset() { p.counter = &counter{n: 500} }

type Tally struct{ total int }

func (t *Tally) Plus(n int)         { t.total += n }
func (t *Tally) Total() int         { return t.total }
func (t *Tally) Send(ch chan<- int) { ch <- t.total }
func (t *Tally) Bump()              { t.total++ }

// Chain: unexported value hop, then an exported pointer embed.
type link struct{ *Tally }

type Chain struct{ link }

func NewChain() *Chain { return &Chain{link{&Tally{}}} }

func (c *Chain) Swap() { c.Tally = &Tally{total: 100} }

// Board: unexported value hop, then the unexported pointer embed.
type gate struct{ *counter }

type Board struct{ gate }

func NewBoard() *Board { return &Board{gate{&counter{}}} }

// Open: exported value hop, then an exported pointer embed.
type Open struct{ *Tally }

type Wide struct{ Open }

func NewWide() *Wide { return &Wide{Open{&Tally{}}} }

// Far: two unexported value hops, then the exported pointer embed.
type inner struct{ link }

type Far struct{ inner }

func NewFar() *Far { return &Far{inner{link{&Tally{}}}} }
