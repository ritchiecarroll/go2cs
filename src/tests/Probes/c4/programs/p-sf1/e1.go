package main

type Named[T any] interface{ N() string }
type pairE[A, B any] struct{ s string }
func (p *pairE[A, B]) N() string { return p.s }
func AsA[A, B any](s string) Named[A] { return &pairE[A, B]{s} }
func AsB[A, B any](s string) Named[B] { return &pairE[A, B]{s} }
func e1() { println(AsA[int, string]("a").N(), AsB[int, string]("b").N()) }