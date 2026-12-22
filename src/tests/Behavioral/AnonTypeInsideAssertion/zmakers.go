package main

type label string

func (l label) Name() string { return string(l) }

type maker struct{}

func (maker) rows() any { return []struct{ N int }{{33}} }

func makeSlice() any               { return []struct{ N int }{{1}, {2}} }
func MakeSlice() any               { return []struct{ N int }{{3}} }
func makeTyped() []struct{ N int } { return []struct{ N int }{{4}} }
func MakeTyped() []struct{ N int } { return []struct{ N int }{{5}} }

var rows = []struct{ N int }{{21}}
var Rows = []struct{ N int }{{22}}

func makeAppended() any {
	var s []struct{ N int }
	for i := range 2 {
		s = append(s, struct{ N int }{i + 40})
	}
	return s
}

func makeMap() any      { return map[string]struct{ N int }{"a": {6}} }
func makeBoth() any     { return map[struct{ K string }]struct{ N int }{{"a"}: {7}} }
func makePointers() any { return []*struct{ N int }{{8}} }
func makePointer() any  { return &[]struct{ N int }{{9}} }
func makeArray() any    { return [2]struct{ N int }{{1}, {2}} }

func makeChan() any {
	c := make(chan struct{ N int }, 2)
	c <- struct{ N int }{11}
	return c
}

func makeFunc() any {
	return func(a struct{ N int }) struct{ M string } { return struct{ M string }{string(rune('a' + a.N))} }
}

func makeBox() any { return box[[]struct{ N int }]{[]struct{ N int }{{13}}} }

func makeNested() any {
	return map[string][]struct{ L []struct{ Q int } }{"a": {{L: []struct{ Q int }{{14}}}}}
}

func makeInterfaces() any { return []interface{ Name() string }{label("i")} }
func MakeInterfaces() []interface{ Name() string } {
	return makeInterfaces().([]interface{ Name() string })
}
func makeInterfaceMap() any { return map[string]interface{ Name() string }{"a": label("j")} }

func makeTagged() any {
	return []struct {
		N int `json:"n"`
	}{{15}}
}

func makeInt64() any { return []struct{ N int64 }{{16}} }

type row struct{ N int }

func makeNamed() any { return []row{{17}} }

func makeTable() any {
	return struct {
		Name  string
		Cases []struct{ In, Out int }
	}{"t", []struct{ In, Out int }{{1, 2}, {3, 4}}}
}

func makeNode() any {
	return struct {
		N    int
		Next *struct{ P int }
	}{1, &struct{ P int }{2}}
}

func MakeTable() struct {
	Name  string
	Cases []struct{ In, Out int }
} {
	return makeTable().(struct {
		Name  string
		Cases []struct{ In, Out int }
	})
}

var Table = MakeTable()
