package main

type PairH [2]int
func (p PairH) Key() int { return p[0] }
func innerH[K comparable, T interface{ ~[2]int; Key() K }](v T) K { return v.Key() }
func outerH[K comparable, T interface{ ~[2]int; Key() K }](v T) K { return innerH[K](v) }
func h1() { println(outerH[int](PairH{7, 8})) }