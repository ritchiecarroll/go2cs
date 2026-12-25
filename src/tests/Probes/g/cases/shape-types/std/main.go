package main

import (
	"fmt"
	"bytes"
	"sync/atomic"
	"net/url"
	"encoding/json"
	"time"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(*bytes.Buffer, *atomic.Pointer[Loc], url.Values) json.RawMessage, m map[time.Month]*url.URL) string
}

type impl struct{ calls int }

func (*impl) M(fn func(*bytes.Buffer, *atomic.Pointer[Loc], url.Values) json.RawMessage, m map[time.Month]*url.URL) string { var p atomic.Pointer[Loc]; p.Store(&Loc{8}); return string(fn(bytes.NewBufferString("b"), &p, url.Values{"q": {"1"}})) + m[time.May].Host }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(b *bytes.Buffer, p *atomic.Pointer[Loc], v url.Values) json.RawMessage { return json.RawMessage(fmt.Sprint(b.String(), p.Load().N, v.Encode())) }, map[time.Month]*url.URL{time.May: {Host: "h"}})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
