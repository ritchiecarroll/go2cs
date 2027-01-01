// Package nodes finds a struct of its own from the first element of a slice that an importer makes.
package nodes

import "unsafe"

type Node struct {
	Cells [4]int32
	Next  *Node
	Tag   string
}

// Of finds the node of its first cell.
func Of(c *int32) *Node { return (*Node)(unsafe.Pointer(c)) }

func (n *Node) All() []int32 { return n.Cells[:] }

func (n Node) Tail() []int32 { return n.Cells[1:] }
