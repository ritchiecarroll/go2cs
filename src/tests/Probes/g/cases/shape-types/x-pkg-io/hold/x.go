package hold

import (
	"example.test/xpkgio/deep/io"
	. "example.test/xpkgio/def"
	"fmt"
	sio "io"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(t io.T, r sio.Reader) io.K { b, _ := sio.ReadAll(r); return io.K(fmt.Sprint(t.N, string(b))) }, map[io.K]sio.Reader{"k": nil}))
}
