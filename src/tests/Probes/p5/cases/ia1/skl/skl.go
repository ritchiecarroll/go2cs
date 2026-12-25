package skl

import (
	"go/token"
	"unsafe"
)

type links struct{ next, prev uint32 }

type node struct {
	off   uint32
	links [4]links
}

type List struct{ nodes []byte }

func (s *List) Add() *node {
	n := len(s.nodes)
	s.nodes = append(s.nodes, make([]byte, unsafe.Sizeof(node{}))...)
	nd := (*node)(unsafe.Pointer(&s.nodes[n]))
	nd.off = uint32(n)
	nd.links[2].prev = uint32(n + 1)
	return nd
}

func (s *List) At(n int) (uint32, uint32) {
	nd := (*node)(unsafe.Pointer(&s.nodes[n]))
	return nd.off, nd.links[2].prev
}

func Tok() string { return token.ADD.String() }
