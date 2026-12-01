package main

import "fmt"

type row struct {
	cells [3]int
	name  string
}

type table struct {
	rows []row
}

var gt = make([]row, 2)

func (t *table) ptrRecv(i, j int) *int { return &t.rows[i].cells[j] }

func (t table) valRecv(i, j int) *int { return &t.rows[i].cells[j] }

func param(rows []row, i, j int) *int { return &rows[i].cells[j] }

func ptrParam(t *table, i, j int) *int { return &t.rows[i].cells[j] }

func main() {
	t := &table{rows: make([]row, 2)}
	*t.ptrRecv(1, 2) = 1
	*t.valRecv(1, 1) = 2
	*param(t.rows, 1, 0) = 3
	*ptrParam(t, 0, 0) = 4
	p := &gt[1].cells[2]
	*p = 5
	local := make([]row, 2)
	q := &local[1].cells[0]
	*q = 6
	for i := range local {
		r := &local[i].cells[1]
		*r += 7
	}
	fmt.Println(t.rows[1].cells, t.rows[0].cells, gt[1].cells, local[0].cells, local[1].cells)
}
