package lib

type Named struct{ N string }

func (n Named) Name() string { return "lib " + n.N }

type Node struct{ N int }

func (n *Node) Name() string { n.N++; return "node" }

type Option[T any] interface{ Name() string }

type Keyed[K comparable, V any] interface {
	Name() string
}
