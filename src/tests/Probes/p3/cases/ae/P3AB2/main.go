package main

import "fmt"

type Row []string
type Rows [][]string
type M map[string]int
type Ms []map[string]int
type C chan int
type Cs []chan int

func main() {
	var rows Rows
	var nilRow Row
	r := Row{"a", "b"}
	rows = append(rows, nilRow, r, Row{}, Row(nil))
	r[0] = "z"
	fmt.Println(rows[0] == nil, rows[1], rows[2] == nil, rows[3] == nil, len(rows), cap(rows[1]))
	rows[1][1] = "y"
	fmt.Println(r, len(rows[0]), len(rows[2]))
	var ms Ms
	var nm M
	m := M{"a": 1}
	ms = append(ms, nm, m)
	m["b"] = 2
	fmt.Println(ms[0] == nil, len(ms[0]), len(ms[1]), ms[1]["b"])
	ms[1]["c"] = 3
	fmt.Println(len(m))
	var cs Cs
	var nc C
	c := make(C, 1)
	cs = append(cs, nc, c)
	c <- 5
	fmt.Println(cs[0] == nil, <-cs[1], cs[1] == (chan int)(c))
	fmt.Printf("%T %T %T %T %T %T\n", rows, rows[1], ms, ms[1], cs, cs[1])
}
