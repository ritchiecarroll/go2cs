package loser

// Ranked is a constraint no generic of this package uses.
type Ranked interface {
	Rank() int
}
