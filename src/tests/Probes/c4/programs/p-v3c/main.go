package main

import "fmt"

type Pn struct{ n int }

func (p *Pn) Next() *Pn { return &Pn{p.n + 1} }
func nx[T any, PT interface{ *T; Next() PT }](p PT) PT { return p.Next() }

func main() { fmt.Println(nx(&Pn{3}).n) }
