// Package template is the fork that html aliases.
package template

type FuncMap map[string]any

type Node struct{ Name string }

func (n *Node) String() string { return "node " + n.Name }
func (n Node) Kind() int       { return len(n.Name) }

type Lister interface{ Kind() int }
