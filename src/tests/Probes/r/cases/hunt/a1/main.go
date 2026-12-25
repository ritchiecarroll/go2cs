package main

import "fmt"

type Instr interface {
	comparable
	Name() string
}

type vrState[I Instr] struct {
	in I
	n  int
}

type regInUseSet[I Instr] [4]*vrState[I]

func newSet[I Instr]() regInUseSet[I] {
	var ret regInUseSet[I]
	ret.reset()
	return ret
}

func (rs *regInUseSet[I]) reset() { clear(rs[:]) }

func (rs *regInUseSet[I]) add(r int, v *vrState[I]) {
	if r >= 4 {
		return
	}
	rs[r] = v
}

func (rs *regInUseSet[I]) has(r int) bool { return r < 4 && rs[r] != nil }

type alloc[I Instr] struct {
	set regInUseSet[I]
}

type ins string

func (i ins) Name() string { return string(i) }

func main() {
	a := &alloc[ins]{set: newSet[ins]()}
	a.set.add(2, &vrState[ins]{in: "mov", n: 7})
	for i := range 5 {
		fmt.Println(i, a.set.has(i))
	}
	fmt.Println(a.set[2].in.Name(), a.set[2].n)
}
