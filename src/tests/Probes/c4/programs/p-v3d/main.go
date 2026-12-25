package main

import "fmt"

type It struct{ n int }

func (p *It) Name() string { return "it" }

type Box[S any, P interface{ *S; Name() string }] struct{ s S }

func (b Box[S, P]) Do() string { return P(&b.s).Name() }

func main() { fmt.Println(Box[It, *It]{}.Do()) }
