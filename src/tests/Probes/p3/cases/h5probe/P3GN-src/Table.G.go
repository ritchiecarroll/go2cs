package main

type Table struct{ Rows []string }

func (t *Table) Add(row string) { t.Rows = append(t.Rows, row) }

func (t Table) Len() int { return len(t.Rows) }
