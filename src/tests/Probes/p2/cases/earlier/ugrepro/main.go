package main

import "fmt"

// CS1929 shape: a struct embeds a VALUE struct and an INTERFACE; the interface it implements is the union.
type Writer interface{ Write() string }
type Converter interface{ Convert() string }
type Both interface {
	Writer
	Converter
}

type convertFailer struct{}

func (convertFailer) Convert() string { return "convert unsupported" }

type writeWrapper struct {
	convertFailer
	Writer
}

type w struct{}

func (w) Write() string { return "written" }

// CS0029 shape: a for-init that copies a pointer parameter the body reads through.
type node struct {
	parent *node
	v      int
}

func (n *node) depth() (d int) {
	for ; n != nil; n = n.parent {
		d++
	}
	return
}

func walk(path *node) []int {
	var out []int
	if path != nil {
		out = make([]int, path.depth())
		for k, p := len(out)-1, path; k >= 0; k-- {
			out[k] = p.v
			p = p.parent
		}
	}
	return out
}

func main() {
	var b Both = writeWrapper{Writer: w{}}
	fmt.Println(b.Write(), b.Convert())
	fmt.Println(walk(&node{&node{nil, 1}, 2}))
}
