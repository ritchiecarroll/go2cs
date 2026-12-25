package def

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(struct{ A Loc }) int, m map[Key]struct{}) int
}
