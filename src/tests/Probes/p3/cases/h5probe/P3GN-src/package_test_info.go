package main

type TI struct{ v int }

func (t TI) Twice() int { return t.v * 2 }
