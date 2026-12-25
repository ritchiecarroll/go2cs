package lib

type Pair = struct{ A, B int }

func Pairs() any { return []Pair{{1, 2}} }

func Local() any {
	type t = struct{ X int }
	return t{7}
}

func Other() any {
	type t = struct{ Y string }
	return t{"y"}
}
