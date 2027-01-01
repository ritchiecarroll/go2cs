package lib

// Table and Record have fields that hold structs with no name, by value and behind each kind of type.
type Table struct {
	In   struct{ A int }
	Make func(int) struct{ B string }
	Map  map[string]struct{ A int }
	Ptr  *struct{ A int }
	List []struct{ A int }
	Arr  [2]struct{ A int }
	N    int
}

// Defined is written over Table.
type Defined Table

// Rows has the type of Table's fields, with no name.
var Rows struct {
	In   struct{ A int }
	Make func(int) struct{ B string }
	Map  map[string]struct{ A int }
	Ptr  *struct{ A int }
	List []struct{ A int }
	Arr  [2]struct{ A int }
	N    int
}

func init() {
	Rows.In.A = 1
	Rows.Make = func(i int) struct{ B string } { return struct{ B string }{string(rune('a' + i))} }
	Rows.Map = map[string]struct{ A int }{"k": {2}}
	Rows.Ptr = &struct{ A int }{3}
	Rows.List = []struct{ A int }{{4}, {5}}
	Rows.Arr[1].A = 6
	Rows.N = 7
}

type Holder struct {
	In struct{ A, B int }
	N  int
}

// Pair is a named struct with the fields of Pairs, which has no name.
type Pair struct {
	In struct{ A int }
	N  [2]int
}

var Pairs struct {
	In struct{ A int }
	N  [2]int
}

func NewPair() *Pair { return &Pair{N: [2]int{5, 6}} }

// Signals holds the empty struct, which is one type everywhere.
type Signals struct {
	Done chan struct{}
	Set  map[string]struct{}
	N    [2]int
}
