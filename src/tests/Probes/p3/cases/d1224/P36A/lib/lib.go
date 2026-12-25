// Hidden types that an exported alias names in each position the walk follows.
package lib

import (
	"fmt"
	"strconv"
)

type gauge struct{ n int }

func (g *gauge) Set(s string) { g.n, _ = strconv.Atoi(s) }
func (g gauge) Show() string  { return "gauge " + strconv.Itoa(g.n) }

type Gauge = gauge

type meter struct{ n int }

func (m *meter) Set(s string) { m.n, _ = strconv.Atoi(s); m.n *= 2 }
func (m meter) Show() string  { return "meter " + strconv.Itoa(m.n) }

type MeterPtr = *meter

func NewMeter(n int) MeterPtr { return &meter{n} }

type dial struct{ n int }

func (d *dial) Set(s string) { d.n = len(s) }
func (d dial) Show() string  { return "dial " + strconv.Itoa(d.n) }

type Dials = []dial

func NewDials(n int) Dials {
	ds := make(Dials, n)
	for i := range ds {
		ds[i].n = i + 1
	}
	return ds
}

type knob struct{ n int }

func (k *knob) Set(s string) { k.n = len(s) * 10 }
func (k knob) Show() string  { return "knob " + strconv.Itoa(k.n) }

type Knobs = [2]knob

func NewKnobs() Knobs { return Knobs{{1}, {2}} }

type key string

func (k key) Show() string { return "key " + string(k) }

type lamp struct{ on bool }

func (l *lamp) Set(s string) { l.on = s == "on" }
func (l lamp) Show() string  { return "lamp " + strconv.FormatBool(l.on) }

type Board = map[key]*lamp

func NewBoard() Board { return Board{"hall": {}} }

type wire struct{ n int }

func (w wire) Show() string { return "wire " + strconv.Itoa(w.n) }

type Wires = chan wire

func NewWires() Wires {
	w := make(Wires, 2)
	w <- wire{4}
	w <- wire{5}
	return w
}

type Cell[T any] struct{ V T }

func (c Cell[T]) Show() string { return fmt.Sprint("cell ", c.V) }

type core struct{ n int }

func (c *core) Set(s string)   { c.n, _ = strconv.Atoi(s) }
func (c *core) Show() string   { return "core " + strconv.Itoa(c.n) }
func (c *core) String() string { return "c" + strconv.Itoa(c.n) }

type CoreCell = Cell[Cell[*core]]

func NewCoreCell(n int) CoreCell { return CoreCell{Cell[*core]{&core{n}}} }
