package main

type n1 string

func (n n1) Name() string { return string(n) }

type holder struct{ items []struct{ N int } }

func (h holder) with() holder { h.items = []struct{ N int }{{31}}; return h }
func (h holder) make() any    { return []struct{ N int }{{33}} }

type Holder struct{ Items []struct{ N int } }

func (h Holder) With() Holder { h.Items = append(h.Items, struct{ N int }{32}); return h }

var data = []struct{ N int }{{21}}
var Data = []struct{ N int }{{22}}
var dataTyped []struct{ N int } = []struct{ N int }{{23}}
var DataTyped []struct{ N int } = []struct{ N int }{{24}}

func make2() []struct{ N int }  { return []struct{ N int }{{9}, {10}} }
func mkSlice() any              { return []struct{ N int }{{1}, {2}} }
func MkSlice() any              { return []struct{ N int }{{3}} }
func MkTyped() []struct{ N int } { return []struct{ N int }{{4}} }
func mkTyped() []struct{ N int } { return []struct{ N int }{{5}} }
func mkMap() any                { return map[string]struct{ N int }{"a": {6}} }
func mkBoth() any {
	return map[struct{ K string }]struct{ N int }{{"a"}: {7}}
}
func mkPtrs() any  { return []*struct{ N int }{{8}} }
func mkPtr() any   { return &[]struct{ N int }{{9}} }
func mkArray() any { return [2]struct{ N int }{{1}, {2}} }
func mkChan() any {
	c := make(chan struct{ N int }, 2)
	c <- struct{ N int }{11}
	return c
}
func mkFunc() any {
	return func(a struct{ N int }) struct{ M string } { return struct{ M string }{string(rune('a' + a.N))} }
}
func mkBox() any      { return box[struct{ N int }]{struct{ N int }{12}} }
func mkBoxSlice() any { return box[[]struct{ N int }]{[]struct{ N int }{{13}}} }
func mkDeep() any {
	return map[string][]struct{ L []struct{ Q int } }{"a": {{L: []struct{ Q int }{{14}}}}}
}
func mkIfaces() any   { return []interface{ Name() string }{n1("i")} }
func mkIfaceMap() any { return map[string]interface{ Name() string }{"a": n1("j")} }
func mkTagged() any {
	return []struct {
		N int `json:"n"`
	}{{15}}
}
func mk64() any { return []struct{ N int64 }{{16}} }

type rec struct{ N int }

func mkNamed() any { return []rec{{17}} }
func mkAppend() any {
	var s []struct{ N int }
	for i := range 2 {
		s = append(s, struct{ N int }{i + 40})
	}
	return s
}
func other() any                { x := struct{ N int }{50}; return append([]struct{ N int }(nil), x) }
func Other() []struct{ N int } { return nil2() }
func nil2() []struct{ N int }  { return make([]struct{ N int }, 1) }
