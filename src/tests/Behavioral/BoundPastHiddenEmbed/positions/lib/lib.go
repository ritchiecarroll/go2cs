package lib

import "fmt"

type counter struct{ N int }

func (c counter) Read() int     { return c.N }
func (c counter) Add(d int) int { return c.N + d }
func (c counter) Show()         { fmt.Println("show", c.N) }
func (c *counter) Inc()         { c.N++ }
func (c *counter) Next() int    { c.N++; return c.N }

type In struct{ *counter }

func NewIn(n int) *In    { return &In{&counter{n}} }
func (i *In) Swap(n int) { i.counter = &counter{n} }

type Tally struct{ N int }

func (t *Tally) Bump()    { t.N++ }
func (t *Tally) Get() int { return t.N }

type cell struct{ Tally }
type Row struct{ *cell }

func NewRow(n int) *Row   { return &Row{&cell{Tally{n}}} }
func (r *Row) Swap(n int) { r.cell = &cell{Tally{n}} }
