package def

type Loc struct{ N int }
type Key string

type I interface {
	M(m map[Key]Loc) int
}
