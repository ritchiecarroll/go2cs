package main

import (
	"fmt"
	str "strings"
	tm "time"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(*str.Builder) tm.Duration, m map[tm.Duration]*str.Reader) string
}

type impl struct{ calls int }

func (*impl) M(fn func(*str.Builder) tm.Duration, m map[tm.Duration]*str.Reader) string { var b str.Builder; d := fn(&b); return fmt.Sprint(b.String(), d, m[d].Len()) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(b *str.Builder) tm.Duration { b.WriteString("w"); return tm.Second }, map[tm.Duration]*str.Reader{tm.Second: str.NewReader("abc")})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
