package low

type Buildable[T any] interface {
	Build(s string) error
	*T
}
