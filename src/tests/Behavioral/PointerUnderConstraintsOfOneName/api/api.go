package api

type Object interface{ Name() string }
type Closed[T any] interface{ Get() T }
type Node struct{ N int }

func (n *Node) Name() string   { n.N++; return "api node" }
func (n *Node) Kind() string   { return "api kind" }
func (n *Node) Get() int       { return n.N }
func Own[T Object](x T) string { return "own api " + x.Name() }
