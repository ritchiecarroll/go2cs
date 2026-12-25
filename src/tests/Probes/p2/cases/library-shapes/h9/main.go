package main

import "fmt"

type Instr interface{ comparable }

type Block[I Instr] interface{ First() I }

type state[I Instr, B Block[I]] struct {
	v I
	b B
}

type inUse[I Instr, B Block[I]] [4]*state[I, B]

func newInUse[I Instr, B Block[I]]() inUse[I, B] {
	var ret inUse[I, B]
	return ret
}

func (s *inUse[I, B]) add(i int, st *state[I, B]) { s[i] = st }

type block struct{ n int }

func (b block) First() int { return b.n }

func main() {
	s := newInUse[int, block]()
	s.add(2, &state[int, block]{v: 7, b: block{8}})
	fmt.Println(s[0] == nil, s[2].v, s[2].b.First(), len(s))
}
