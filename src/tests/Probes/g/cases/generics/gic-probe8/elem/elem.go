package elem

type Node struct{ K int }

func (n *Node) Less(o *Node) bool { return n.K < o.K }
