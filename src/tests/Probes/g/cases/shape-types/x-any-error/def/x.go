package def

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(any, error) map[any]error, u func(uintptr, rune, byte, complex128) string) string
}
