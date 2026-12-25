package main

import (
	"fmt"
	"sync/atomic"
)

var tid atomic.Int32

type TLS struct{ id int32 }

func (t *TLS) tid() int32 { return t.id }

func main() {
	id := tid.Add(1)
	t := &TLS{id: id}
	p := &tid
	p.Add(10)
	fmt.Println(id, t.tid(), tid.Load(), p.Load())
}
