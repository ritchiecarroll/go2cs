package low

type Linked[T any, PT any] interface {
	*T
	Link(PT) PT
	Next() PT
}
