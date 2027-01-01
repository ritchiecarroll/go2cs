package lib

// Record is written in another file than Table.
type Record struct {
	In   struct{ A int }
	Make func(int) struct{ B string }
	Map  map[string]struct{ A int }
	Ptr  *struct{ A int }
	List []struct{ A int }
	Arr  [2]struct{ A int }
	N    int
}
