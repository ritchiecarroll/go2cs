package lib2

type Sealer interface{ seal() string }
type Own struct{ N int }

func (Own) seal() string { return "mid" }

type OwnOf[T any] struct{ V T }

func (OwnOf[T]) seal() string { return "mid of" }
func Ask(v any) string {
	if s, ok := v.(Sealer); ok {
		return s.seal()
	}
	return "no"
}
