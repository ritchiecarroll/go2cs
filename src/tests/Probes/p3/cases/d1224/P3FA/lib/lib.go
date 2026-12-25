package lib

type Inner struct {
	Grid [2][2]int
	M    map[string]int
}

type Key struct {
	Code  int
	Text  string
	Cells [3]int
	Tags  []string
	In    Inner
}

func (k Key) String() string { return "key " + k.Text }

type Press Key

func (p Press) String() string { return "press " + p.Text }
func (p *Press) Bump()         { p.Code++ }

type Release Key

func (r Release) String() string { return "release " + r.Text }
func (r *Release) Bump()         { r.Code += 10 }

type Long Release

type Longer Long

type AK = Key

type OverAlias AK

var Calls int

func Next() Press {
	Calls++
	return Press{Code: Calls, Text: "next"}
}

func Make(text string) Press {
	return Press{Code: 1, Text: text, Cells: [3]int{1, 2, 3}, Tags: []string{"t"}, In: Inner{Grid: [2][2]int{{1, 2}, {3, 4}}, M: map[string]int{"m": 1}}}
}

type T1 struct {
	X int `json:"x"`
	Y [2]int
}

type T2 struct {
	X int
	Y [2]int
}

type D1 T1

type D2 T2

func (d D2) Sum() int { return d.X + d.Y[0] + d.Y[1] }

type G[T any] struct{ V T }

type GI G[int]

type GJ G[int]

type Emb struct {
	Key
	Extra int
}

type E1 Emb

type E2 Emb

type Hid struct {
	N     int
	cells [2]int
}

func NewHid(n int) Hid { return Hid{N: n, cells: [2]int{n, n + 1}} }

type H1 Hid

type H2 Hid

func (h H2) Cells() [2]int { return h.cells }
func (h *H2) Set(i, v int) { h.cells[i] = v }
