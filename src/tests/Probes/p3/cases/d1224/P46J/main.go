package main

import (
	"fmt"
	"io"
	"strings"
)

// Types defined over an interface, inside alias targets.
type T any
type R io.Reader
type E error
type table[K comparable, V any] struct{ m map[K]V }
type HashMap = table[T, T]
type Readers = []R
type Fails = map[string]E
type Make = func(T) E
type Ptr = *T

func (t *table[K, V]) put(k K, v V) {
	if t.m == nil {
		t.m = map[K]V{}
	}
	t.m[k] = v
}

func main() {
	var m HashMap
	m.put("k", 1)
	m.put(2, "v")
	rs := Readers{strings.NewReader("abc")}
	buf := make([]byte, 2)
	k, _ := rs[0].Read(buf)
	fs := Fails{"e": io.EOF}
	var mk Make = func(t T) E { return fmt.Errorf("made %v", t) }
	var t T = 7
	var pt Ptr = &t
	fmt.Println(1, len(m.m), m.m["k"], m.m[2], k, string(buf), fs["e"], mk(1), *pt, fmt.Sprintf("%T %T", m, fs))
}
