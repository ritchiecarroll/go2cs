package main

import (
	"fmt"
	"time"
)

// AOT suspect case (R, 2026-11-28): maps keyed the way typescript-go's checker keys them: by POINTER
// (map[*Symbol]...), by a small STRUCT, and by string to a pointer. PerfMap measures map[int]int; these keys go
// through the converted pointer box's and struct's equality and hashing, which Native AOT reaches through its own
// comparer machinery.

type Symbol struct {
	ID    int
	Flags int
}

type key struct {
	a, b int
}

var names = []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta"}

func run(rounds int) int {
	syms := make([]*Symbol, 2048)
	for i := range syms {
		syms[i] = &Symbol{ID: i, Flags: i % 7}
	}
	strs := make([]string, 256)
	for i := range strs {
		strs[i] = fmt.Sprintf("%s%d", names[i%len(names)], i)
	}

	total := 0
	for r := 0; r < rounds; r++ {
		byPtr := make(map[*Symbol]int, len(syms))
		for _, s := range syms {
			byPtr[s] = s.ID + r
		}
		byKey := make(map[key]int)
		for i := 0; i < 1024; i++ {
			byKey[key{i % 64, i % 37}] += i
		}
		byName := make(map[string]*Symbol, len(strs))
		for i, s := range strs {
			byName[s] = syms[i]
		}

		for i, s := range syms {
			total += byPtr[s] + byPtr[syms[(i*7)%len(syms)]]
		}
		for i := 0; i < 1024; i++ {
			if v, ok := byKey[key{i % 64, i % 41}]; ok {
				total ^= v
			}
		}
		for _, s := range strs {
			total += byName[s].Flags
		}
	}
	return total
}

func main() {
	start := time.Now().UnixNano()

	total := run(300)

	elapsed := time.Now().UnixNano() - start
	fmt.Println("checksum:", total)
	fmt.Println("elapsed_ns:", elapsed)
}
