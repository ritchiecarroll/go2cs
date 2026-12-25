// Package u holds a pointer variable in parentheses in a file that a test variant shares.
package u

type Node struct{ N int }

func (p *Node) Name() string { return "node" }

type Namer interface{ Name() string }

// Alias writes through a second name of p.
func Alias(p *Node) *Node {
	x := (p)
	x.N++
	return (x)
}

func AsNamer(p *Node) Namer  { return (p) }
func Same[T any](v T) T      { return (v) }
func isSame(p, q *Node) bool { return (p) == (q) }
