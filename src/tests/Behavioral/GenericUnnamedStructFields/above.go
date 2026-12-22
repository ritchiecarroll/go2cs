package main

// This file is converted before the one that declares Pair, whose field's struct it writes.

func paired[A any, B comparable](k B, v A) *Pair[B, A] {
	p := new(Pair[B, A])
	p.E = append(p.E, struct {
		K B
		V A
	}{k, v})
	return p
}
