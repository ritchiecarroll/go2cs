package mem

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"
	"unsafe"

	"WitnessFuncMapTypes/alt"
	"WitnessFuncMapTypes/geom"
	"WitnessFuncMapTypes/store"
)

type Mem struct{ Text string }

func (m *Mem) reader() io.Reader { return strings.NewReader(m.Text) }

func (m *Mem) Name() string { return "mem " + m.Text }

func (m *Mem) Save(rd io.Reader) error {
	b, err := io.ReadAll(rd)
	m.Text = string(b)
	return err
}

func (m *Mem) Load(offset int, fn func(rd io.Reader) error) error {
	return fn(strings.NewReader(m.Text[offset:]))
}

func (m *Mem) LoadNamed(fn store.LoadFunc) error { return fn(m.reader()) }

func (m *Mem) List(fn func(store.Info) error) error { return fn(store.Info{N: len(m.Text)}) }

func (m *Mem) Open() func() (io.Reader, error) {
	return func() (io.Reader, error) { return m.reader(), nil }
}

func (m *Mem) Parts() map[string]io.Reader {
	return map[string]io.Reader{"head": strings.NewReader(m.Text[:1]), "tail": strings.NewReader(m.Text[1:])}
}

func (m *Mem) Hooks() []func(io.Reader, time.Duration) (int64, error) {
	return []func(io.Reader, time.Duration) (int64, error){
		func(rd io.Reader, d time.Duration) (int64, error) {
			n, err := io.Copy(io.Discard, rd)
			return n + int64(d/time.Second), err
		},
	}
}

func (m *Mem) Each(fn func(rds ...io.Reader) int) int { return fn(m.reader(), m.reader()) }

func (m *Mem) Handlers() map[string]func(io.Reader) error {
	return map[string]func(io.Reader) error{"save": m.Save}
}

func (m *Mem) Visit(fn func(parts map[string]io.Reader, sizes map[time.Duration]int) int) int {
	return fn(m.Parts(), map[time.Duration]int{time.Second: len(m.Text)})
}

func (m *Mem) Files(fn func(f fs.File, rd io.Reader, mode fs.FileMode) string) string {
	return fn(nil, m.reader(), 0o644)
}

func (m *Mem) Stat(fn func(name string, info os.FileInfo) bool) bool { return fn(m.Text, nil) }

func (m *Mem) Size(info os.FileInfo) int64 {
	if info == nil {
		return int64(len(m.Text))
	}

	return info.Size()
}

func (m *Mem) Peek(p unsafe.Pointer, fn func(ps ...unsafe.Pointer) map[string]unsafe.Pointer) int32 {
	n := int32(len(m.Text))
	return *(*int32)(p) + *(*int32)(fn(p, unsafe.Pointer(&n))["last"])
}

func (m *Mem) Nest(fn func(next func(store.Info) []store.Info, modes map[string]fs.FileMode, all []fs.FileMode) func() store.Info) *store.Info {
	twice := func(i store.Info) []store.Info { return []store.Info{i, {N: 2 * i.N}} }
	info := fn(twice, map[string]fs.FileMode{m.Text: 0o600}, []fs.FileMode{0o755, fs.ModeDir})()
	return &info
}

type Ints struct{ Base int }

func (c *Ints) Decode(fn func(e int, rd io.Reader) (int, error)) (int, error) {
	return fn(c.Base, strings.NewReader("12"))
}

func (c *Ints) All() map[string]func([]int, io.Writer) int {
	return map[string]func([]int, io.Writer) int{"sum": func(v []int, w io.Writer) int {
		n := c.Base

		for _, x := range v {
			n += x
		}

		fmt.Fprintln(w, "sum", n)
		return n
	}}
}

// Plane has the methods of a store.Surface by value, and Moving by pointer.
type Plane struct{ Point geom.Point }

func (p Plane) Area() int { return p.Point.X * p.Point.Y }

func (p Plane) At() geom.Point { return p.Point }

func (p Plane) Move(by geom.Point) alt.Spot {
	return geom.Point{X: p.Point.X + by.X, Y: p.Point.Y + by.Y}
}

func (p Plane) Turn(q alt.Same) alt.Same { return alt.Swap(q) }

func (p Plane) Grow(q *geom.Point) { q.X, q.Y = q.X+1, q.Y+2 }

func (p Plane) Corners() map[string][]geom.Point {
	return map[string][]geom.Point{"all": {{X: 0, Y: 0}, p.Point}}
}

func (p Plane) Each(fn func(geom.Point, geom.Shape) bool) int {
	if fn == nil || fn(p.Point, p) {
		return 1
	}

	return 0
}

func (p Plane) Shape() geom.Shape { return p }

func (p Plane) Path() geom.Path { return geom.Path{{Step: p.Point.X}, {Step: 7}} }

func (p Plane) Mark(names ...string) geom.Mark { return geom.Mark{Tag: strings.Join(names, "+")} }

type Moving struct{ Plane }

func (m *Moving) Move(by geom.Point) alt.Spot {
	m.Point.X += by.X
	m.Point.Y += by.Y
	return m.Point
}
