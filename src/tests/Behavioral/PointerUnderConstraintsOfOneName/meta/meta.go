package meta

type Object interface{ Kind() string }
type Closed[T any] interface{ Get() T }
type Node struct{ S string }

func (n *Node) Name() string   { return "meta node" + n.S }
func (n *Node) Kind() string   { return "meta kind" }
func (n *Node) Get() string    { return n.S }
func Own[T Object](x T) string { return "own meta " + x.Kind() }
