// Package sub hands out values of its unexported types.
package sub

type hidden struct {
	N int
	S string
}

func (h hidden) Name() string { return "hidden:" + h.S }

type hiddenFunc func(hidden) hidden
type hiddenIface interface{ Name() string }
type hiddenList []hidden
type box[T any] struct{ V T }
type Box[T any] struct{ V T }

type Pub struct{ N int }

func (p Pub) Get() int             { return p.N }
func (p Pub) Wrap(h hidden) hidden { h.N += p.N; return h }
func (p Pub) low() int             { return 1 }

type Clean struct{ N int }

func (c Clean) Get() int { return c.N }

func Hidden() any          { return hidden{1, "a"} }
func HiddenPtr() any       { return &hidden{2, "b"} }
func HiddenSlice() any     { return []hidden{{3, "c"}} }
func HiddenMap() any       { return map[string]hidden{"k": {4, "d"}} }
func HiddenKeyMap() any    { return map[hidden]int{{5, "e"}: 1} }
func HiddenFunc() any      { return func(h hidden) hidden { h.N++; return h } }
func HiddenNamedFunc() any { return hiddenFunc(func(h hidden) hidden { h.N += 2; return h }) }
func HiddenChan() any      { c := make(chan hidden, 1); c <- hidden{6, "f"}; return c }
func HiddenArray() any     { return [2]hidden{{7, "g"}, {8, "h"}} }
func HiddenList() any      { return hiddenList{{9, "i"}} }
func HiddenBox() any       { return box[int]{10} }
func BoxOfHidden() any     { return Box[hidden]{hidden{11, "j"}} }
func HiddenIfacePtr() any  { var i hiddenIface = hidden{12, "k"}; return &i }
func Anon() any            { return struct{ H hidden }{hidden{13, "l"}} }
func NestedPtr() any       { h := &hidden{14, "m"}; return &h }
func SliceOfMaps() any     { return []map[string][]*hidden{{"k": {{15, "n"}}}} }
func Low(p Pub) int        { return p.low() }
