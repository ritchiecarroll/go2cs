package node

type Node struct {
	V    string
	Next *Node
}

func List(vs ...string) *Node {
	var head *Node
	for i := len(vs) - 1; i >= 0; i-- {
		head = &Node{V: vs[i], Next: head}
	}
	return head
}
