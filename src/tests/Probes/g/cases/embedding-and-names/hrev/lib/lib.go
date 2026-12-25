package lib

type Counter struct{ Hits int }
type A struct{ N int }
type B struct{ N int }
type Outer struct {
	*Counter
	Own int
}
type Amb struct {
	A
	B
	K int
}
