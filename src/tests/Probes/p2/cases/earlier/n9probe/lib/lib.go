package lib

type counter struct{ N int }

func (c *counter) Bump() int { c.N++; return c.N }

type PtrIn struct{ *counter }

func NewPtrIn() *PtrIn { return &PtrIn{&counter{}} }

func (p *PtrIn) Swap() { p.counter = &counter{N: 100} }

func (p *PtrIn) Get() int { return p.counter.N }
