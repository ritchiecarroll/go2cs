package main

import (
	"fmt"
	"strings"
	"sync"
)

type cache struct {
	sync.RWMutex
	m int
}
type layered struct {
	n int
	cache
}
type third struct{ layered }
type byPtr struct{ *cache }
type viaLayer struct{ *layered }
type words struct{ strings.Builder }
type page struct{ words }

func held(m interface {
	TryLock() bool
	Unlock()
}) bool {
	if !m.TryLock() {
		return true
	}
	m.Unlock()
	return false
}

func main() {
	c, l := &cache{}, &layered{}
	for i, v := range []any{c, *c, l, *l, &third{}, third{}, byPtr{c}, &byPtr{c}, viaLayer{l}, &viaLayer{l}, struct{ *layered }{l}} {
		lk, ok := v.(sync.Locker)
		if ok {
			lk.Lock()
		}
		fmt.Println(i, ok, held(c), held(l))
		if ok {
			lk.Unlock()
		}
	}
	p := &page{}
	p.WriteString("page")
	_, s := any(p).(fmt.Stringer)
	_, s2 := any(*p).(fmt.Stringer)
	fmt.Println(s, s2)
	var st fmt.Stringer = p
	fmt.Println(st.String())
	levels()
}
