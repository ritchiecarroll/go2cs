package def

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(Loc) error) error
}
