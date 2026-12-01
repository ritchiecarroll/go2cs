package main

import "fmt"

type HF func(int) int

func (f HF) Call(x int) int { return f(x) }

type M map[string]int

func (m M) Len() int { return len(m) }

type Ch chan int

func (c Ch) Cap() int { return cap(c) }

type PI *int

type Str struct{ s string }

func (s *Str) Set(v string) { s.s = v }

func main() {
	h := HF(func(x int) int { return x + 1 })
	fc := h.Call
	h = func(x int) int { return x * 100 }
	m := M{"a": 1}
	fm := m.Len
	m = M{"a": 1, "b": 2, "c": 3}
	c := make(Ch, 2)
	fch := c.Cap
	c = make(Ch, 9)
	fmt.Println(fc(1), fm(), fch())
	ex := HF.Call
	fmt.Println(ex(h, 2))
	s := Str{"x"}
	set := s.Set
	s = Str{"y"}
	set("z")
	fmt.Println(s.s)
}
