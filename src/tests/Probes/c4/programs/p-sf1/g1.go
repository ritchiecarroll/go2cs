package main

type innerG struct{ n int }
func (i *innerG) Set(n int) { i.n = n }
type baseG struct{ innerG }
func g1() { type local baseG; var l local; f := l.Set; f(3); println(l.n) }