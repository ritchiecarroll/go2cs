// Review probe: a foreign generic value converted inside generic code, two interfaces of one simple name promoted by
// one struct, and skip counts handed on.
package main

import (
	"fmt"

	"go2cs/P3K1/lib"
)

func wrap[N int64 | float64 | string](v N) lib.Agg { return lib.Sum[N]{v} }
func half[N int64 | float64](v N) lib.Agg          { return lib.Pair[N, string]{v, "s"} }
func swap[A, B any](a A, b B) lib.Agg              { return lib.Pair[B, A]{b, a} }
func list[N any](v N) lib.Agg                      { return lib.Sum[[]N]{[]N{v, v}} }
func nest[N any](v N) lib.Agg                      { return lib.Sum[lib.Sum[N]]{lib.Sum[N]{v}} }
func ptr[N any](v N) lib.Agg                       { return &lib.Ptr[N]{v} }
func viaAny[N any](v N) string                     { var a any = lib.Sum[N]{v}; return a.(lib.Agg).Kind() }
func inSlice[N any](v N) []lib.Agg                 { return []lib.Agg{lib.Sum[N]{v}, lib.Pair[N, N]{v, v}} }
func later[N any](v N) func() lib.Agg              { return func() lib.Agg { return lib.Sum[N]{v} } }
func back[N any](a lib.Agg) (N, bool)              { s, ok := a.(lib.Sum[N]); return s.V, ok }

type builder[N any] struct{ v N }

func (b builder[N]) make() lib.Agg  { return lib.Sum[N]{b.v} }
func (b *builder[N]) pair() lib.Agg { return lib.Pair[N, *builder[N]]{b.v, nil} }

type Conn interface{ Close() string }
type libConn = lib.Conn
type impl struct{ n string }

func (i impl) Close() string { return "close " + i.n }
func (i impl) Read() string  { return "read " + i.n }

type both struct {
	Conn
	libConn
}
type outer struct {
	both
	extra int
}

func mine(skip int) string     { return lib.Take(skip + 1) }
func chain(skip int) string    { return mine(skip + 1) }
func (o outer) where() string  { return lib.Deep(o.extra) }
func plainCall() string        { return lib.Capture(0) }

func main() {
	fmt.Println("01", wrap(int64(6)).Kind(), "|", wrap(1.5).Kind(), "|", wrap("x").Kind())
	fmt.Println("02", half(int64(2)).Kind(), "|", half(2.5).Kind())
	fmt.Println("03", swap(1, "a").Kind(), "|", swap("b", 2.5).Kind())
	fmt.Println("04", list(7).Kind(), "|", list("z").Kind())
	fmt.Println("05", nest(8).Kind(), "|", ptr(uint8(9)).Kind(), "|", ptr("p").Kind())
	fmt.Println("06", viaAny(3), "|", viaAny(true))
	for _, a := range inSlice(int32(4)) {
		fmt.Println("07", a.Kind())
	}
	fmt.Println("08", later(5)().Kind(), "|", later([2]int{1, 2})().Kind())
	v, ok := back[int](lib.Sum[int]{11})
	w, ok2 := back[string](lib.Sum[int]{11})
	fmt.Println("09", v, ok, w == "", ok2)
	fmt.Println("10", builder[uint]{3}.make().Kind(), "|", (&builder[string]{"s"}).pair().Kind())
	var closed lib.Agg = lib.Sum[int64]{1}
	fmt.Println("11", closed.Kind(), closed == wrap(int64(1)), closed == wrap(int64(2)))

	b := both{impl{"a"}, impl{"b"}}
	var c Conn = b
	var r lib.Conn = b
	fmt.Println("12", c.Close(), "|", r.Read(), "|", b.Close(), "|", b.Read())
	o := outer{b, 0}
	c, r = o, &o
	_, isLib := any(o).(lib.Conn)
	_, isOwn := any(&b).(Conn)
	fmt.Println("13", c.Close(), "|", r.Read(), isLib, isOwn)

	fmt.Println("14", lib.Take(0), "|", lib.Deep(0), "|", lib.Fixed())
	fmt.Println("15", mine(0), "|", chain(0), "|", plainCall())
	fmt.Println("16", lib.Twice(0), "|", lib.Cond(0, true), "|", lib.Cond(0, false))
	fmt.Println("17", lib.Loop(0, 0), "|", lib.Loop(0, 3), "|", lib.Same(0))
	l := lib.Logger{}
	fmt.Println("18", l.Where(), "|", (&l).At(0), "|", lib.Via(lib.Take, 0), "|", lib.Via(mine, 0))
	f := func() string { return lib.Deep(0) }
	func() {
		defer func() { fmt.Println("19", f(), "|", o.where(), "|", lib.Take(1)) }()
	}()
}
