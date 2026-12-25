package main

type Host struct{ n int }

func (h *Host) Bump() { h.n++ }
