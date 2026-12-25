package lib

type counter struct{ N int }

func (c *counter) Inc() { c.N++ }

type PtrIn struct{ *counter }

func NewPtrIn() *PtrIn { return &PtrIn{&counter{}} }

func (p *PtrIn) Swap() { p.counter = &counter{N: 100} }

func (p *PtrIn) Get() int { return p.counter.N }

type Tally struct{ N int }

func (t *Tally) Plus() { t.N++ }

type link struct{ *Tally }

type Chain struct{ link }

func NewChain() *Chain { return &Chain{link{&Tally{}}} }

func (c *Chain) Swap() { c.Tally = &Tally{N: 100} }

func (c *Chain) Get() int { return c.Tally.N }

type gate struct{ *counter }

type Board struct{ gate }

func NewBoard() *Board { return &Board{gate{&counter{}}} }

func (b *Board) Swap() { b.counter = &counter{N: 100} }

func (b *Board) Get() int { return b.counter.N }
