package api

type Object interface{ GetName() string }

type Node struct{ Name string }

func (n *Node) GetName() string { return n.Name }

type Item struct{ ID string }

func (i Item) GetName() string { return i.ID }
