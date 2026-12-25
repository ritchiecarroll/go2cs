package main

import "fmt"

type Instr interface {
	comparable
	Name() string
}

type Block[I Instr] interface {
	comparable
	First() I
}

type state[I Instr, B Block[I]] struct {
	buf [4]byte
	in I
	b  B
}

type table[I Instr, B Block[I]] [4]*state[I, B]

func (t *table[I, B]) add(i int, in I, b B) { t[i] = &state[I, B]{in: in, b: b} }

func (t *table[I, B]) has(i int) bool { return t[i] != nil }

type ins struct{ name string }

func (i *ins) Name() string { return i.name }

type blk struct{ first *ins }

func (b *blk) First() *ins { return b.first }

func main() {
	var t table[*ins, *blk]
	in := &ins{"mov"}
	t.add(2, in, &blk{in})
	for i := range t {
		fmt.Println(i, t.has(i))
	}
	fmt.Println(t[2].in.Name(), t[2].b.First().Name())
}
