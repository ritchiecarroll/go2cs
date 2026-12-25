package dom

type Gen[T any] struct {
	V   T
	Arr [2]T
	S   []T
	M   map[string]T
	P   *T
}

type GenInt Gen[int]
type GenInts GenInt

type Plain struct {
	A int
	B [2]int
}
type PlainB Plain
type PlainC PlainB

func Make(v int) Gen[int] {
	p := v * 10
	return Gen[int]{V: v, Arr: [2]int{v, v + 1}, S: []int{v}, M: map[string]int{"k": v}, P: &p}
}
