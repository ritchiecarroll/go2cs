package main

import (
	"bytes"
	"fmt"
	"sync"
	"sync/atomic"
)

type st struct {
	mu   sync.Mutex
	once sync.Once
	n    atomic.Int64
	buf  bytes.Buffer
}

type wrap struct{ st }

type named struct{ s st }

func (w *wrap) inside() bool {
	(*w).st.mu.Lock()
	ok := (*w).st.mu.TryLock()
	(*w).st.mu.Unlock()
	return ok
}

func main() {
	w := &wrap{}
	(*w).st.mu.Lock()
	ok := (*w).st.mu.TryLock()
	fmt.Println("mutex locked trylock:", ok)
	(*w).st.mu.Unlock()
	ok = (*w).st.mu.TryLock()
	fmt.Println("mutex unlocked trylock:", ok)
	w.mu.Unlock()

	c := 0
	(*w).st.once.Do(func() { c++ })
	(*w).st.once.Do(func() { c++ })
	fmt.Println("once count:", c)

	(*w).st.n.Store(7)
	fmt.Println("atomic store:", w.n.Load())

	w.buf.WriteString("abc")
	(*w).st.buf.Reset()
	fmt.Println("buffer len after reset:", w.buf.Len())

	nm := &named{}
	(*nm).s.mu.Lock()
	fmt.Println("named field trylock:", nm.s.mu.TryLock())
	nm.s.mu.Unlock()

	fmt.Println("inside pointer method:", w.inside())
}
