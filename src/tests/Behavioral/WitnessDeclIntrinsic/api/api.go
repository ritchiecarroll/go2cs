// Package api declares the objects and their interface (k8s.io/apimachinery's role). It has no generics.
package api

// Object is runtime.Object's role: an interface of another package that a library constrains its generics with.
type Object interface {
	GetName() *string
}

type Pod struct{ Name string }

func (p *Pod) GetName() *string { return &p.Name }

type Node struct{ ID string }

func (n *Node) GetName() *string { return &n.ID }
