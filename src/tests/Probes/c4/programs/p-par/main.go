package main

import "fmt"

type S struct{ X int }

func main() {
	var i, j, k = 0, 0, 0
	var x []*int
	var p *S
	func() {
		defer func() { fmt.Println(i, recover()) }()
		i, x[0] = 1, nil
	}()
	func() {
		defer func() { fmt.Println(j, recover()) }()
		j, p.X = 1, 2
	}()
	func() {
		defer func() { fmt.Println(k, recover()) }()
		k, *(*int)(nil) = 1, 2
	}()
}
