package def

type Loc struct{ N int }
type Key string
type F func(Loc) F
type MF map[Key]F

type I interface {
	M(fn func(F, MF) F) bool
}
