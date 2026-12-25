package array

// Item is a type of a package named like a type of the runtime library.
type Item struct{ N int }

func New(n int) *Item { return &Item{N: n} }

func (i *Item) Count() int { i.N++; return i.N }
