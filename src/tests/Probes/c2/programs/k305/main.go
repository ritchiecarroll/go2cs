package main

import "fmt"

func take[T any](p *struct{ Q T }) T { return p.Q }

type reader[T any] interface{ read() struct{ Q T } }

type one struct{}

func (one) read() struct{ Q int } { return struct{ Q int }{3} }

func main() {
	x := struct{ Q int }{1}
	var r reader[int] = one{}
	fmt.Println(take(&x), r.read())
}
