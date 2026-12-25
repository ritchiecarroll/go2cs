package def

type Loc struct{ N int }
type Key string

type I interface {
	M() func(k Key) (l Loc, err error)
}
