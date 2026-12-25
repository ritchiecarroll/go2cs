package main

import (
	"fmt"
	"example.test/pkgio/deep/io"
	sio "io"
	"strings"
)


type I interface {
	M(fn func(io.T, sio.Reader) io.K, m map[io.K]sio.Reader) string
}

type impl struct{ calls int }

func (*impl) M(fn func(io.T, sio.Reader) io.K, m map[io.K]sio.Reader) string { return string(fn(io.T{N: 1}, strings.NewReader("ab")))+fmt.Sprint(m["k"] == nil) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(t io.T, r sio.Reader) io.K { b, _ := sio.ReadAll(r); return io.K(fmt.Sprint(t.N, string(b))) }, map[io.K]sio.Reader{"k": nil})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
