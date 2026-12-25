package lib

type counter struct{ n int }

func (c *counter) Inc()                { c.n++ }
func (c *counter) Add(d int)           { c.n += d }
func (c *counter) N() int              { return c.n }
func (c *counter) Send(ch chan<- int)  { ch <- c.n }

// PtrIn embeds its unexported embed by pointer.
type PtrIn struct{ *counter }

func NewPtrIn() *PtrIn { return &PtrIn{&counter{}} }

type Tally struct{ total int }

func (t *Tally) Plus(n int) { t.total += n }
func (t *Tally) Total() int { return t.total }

// Chain: unexported value hop, then an exported pointer embed.
type link struct{ *Tally }

type Chain struct{ link }

func NewChain() *Chain { return &Chain{link{&Tally{}}} }

// Board: unexported value hop, then the unexported pointer embed.
type gate struct{ *counter }

type Board struct{ gate }

func NewBoard() *Board { return &Board{gate{&counter{}}} }

// Open: exported value hop, then an exported pointer embed.
type Open struct{ *Tally }

type Wide struct{ Open }

func NewWide() *Wide { return &Wide{Open{&Tally{}}} }
