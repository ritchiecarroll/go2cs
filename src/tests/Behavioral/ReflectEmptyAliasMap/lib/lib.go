package lib

type Set = map[[16]byte]bool

type Points = map[string][2]int

type Keyed[K comparable] = map[K]string

func New() Set { return Set{} }
