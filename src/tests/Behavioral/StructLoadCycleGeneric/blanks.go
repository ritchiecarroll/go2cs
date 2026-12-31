// Blank fields that close a cycle, and the garbage collector.
package main

import (
	"fmt"
	"runtime"
)

type BWrap[T any] struct {
	items []T
	n     int
}
type BNode struct {
	k BKids
	v int
}
type BKids struct {
	_ []BNode
	n int
	_ BWrap[BNode]
}

func blanks() {
	k := BNode{k: BKids{n: 4}, v: 1}
	fmt.Println(k.k.n, k.v)
	fmt.Printf("%v\n", k)
}

type Doc struct {
	b    Block
	name string
}
type Block struct{ kids Wrap[Doc] }

// Only the stored field keeps these values alive over a collection.
func kept() {
	docs := make([]Doc, 50)
	for i := range docs {
		docs[i].b.kids.items = make([]Doc, 3)
		docs[i].b.kids.items[2].name = fmt.Sprint("kept ", i)
		docs[i].b.kids.last = &Doc{name: fmt.Sprint("last ", i)}
	}
	for range 5 {
		runtime.GC()
		sink = make([]byte, 1<<20)
	}
	n := 0
	for i := range docs {
		if docs[i].b.kids.items[2].name == fmt.Sprint("kept ", i) && docs[i].b.kids.last.name == fmt.Sprint("last ", i) {
			n++
		}
	}
	fmt.Println(n)
}

var sink []byte
