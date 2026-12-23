package elem

type Node struct{ N int }

func (n *Node) Double() *Node { return &Node{n.N * 2} }
func (n *Node) Value() int    { return n.N }
func (n *Node) Key() string   { return "node" }
