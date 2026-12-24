package lib

import "fmt"

type Holder[E any] struct{ V E }

func (h Holder[E]) Get() E { return h.V }

type Valued[E any] interface {
	~struct{ V E }
	Get() E
}

func Show[E any, H Valued[E]](h H) string { return fmt.Sprintf("%T %v", h, h) }
