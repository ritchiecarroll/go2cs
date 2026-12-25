package hold

import (
	. "example.test/ximportalias/def"
	"fmt"
	str "strings"
	tm "time"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(b *str.Builder) tm.Duration { b.WriteString("w"); return tm.Second }, map[tm.Duration]*str.Reader{tm.Second: str.NewReader("abc")}))
}
