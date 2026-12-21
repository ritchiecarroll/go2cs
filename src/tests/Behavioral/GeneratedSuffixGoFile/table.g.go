// A Go file named like generated output (table.g.go). Converted as table.g.cs it would fall where
// go2cs-gen treats a file as generated, not converted, and every type in it would go ungenerated.
package main

type Table struct {
	Rows []string
}

func (t *Table) Add(row string) {
	t.Rows = append(t.Rows, row)
}

func (t Table) Len() int {
	return len(t.Rows)
}
