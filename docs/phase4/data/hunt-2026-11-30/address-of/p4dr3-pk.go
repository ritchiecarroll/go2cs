package main

import "fmt"

type row struct {
	cells [3]int
	inner struct{ pair [2]int }
}

type table struct {
	rows []row
}

func whole(t *table, i int) *[3]int { return &t.rows[i].cells }

func elem(t *table, i, j int) *int { return &t.rows[i].cells[j] }

func nested(t *table, i, j int) *int { return &t.rows[i].inner.pair[j] }

func local(i, j int) int {
	t := &table{rows: make([]row, 2)}
	p := &t.rows[i].cells[j]
	*p = 9
	return t.rows[i].cells[j]
}

func slicePtr(rows *[]row, i, j int) *int { return &(*rows)[i].cells[j] }

func main() {
	t := &table{rows: make([]row, 2)}
	whole(t, 1)[0] = 1
	*elem(t, 1, 1) = 2
	*nested(t, 1, 1) = 3
	*slicePtr(&t.rows, 0, 2) = 4
	fmt.Println(t.rows[1].cells, t.rows[1].inner.pair, t.rows[0].cells, local(1, 2))
}
