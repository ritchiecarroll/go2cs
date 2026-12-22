package main

// This file does not import unsafe: a store through a converted field pointer needs none.
func (h *holder) reset() { *(*[3]int)(&h.s) = [3]int{3, 2, 1} }
