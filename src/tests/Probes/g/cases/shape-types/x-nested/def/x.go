package def

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(func(map[Key]func(Loc) Key) Loc) map[Key]map[Key]Loc) int
}
