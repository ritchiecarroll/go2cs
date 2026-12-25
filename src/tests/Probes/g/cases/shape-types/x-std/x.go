package main

import (
	"bytes"
	"encoding/json"
	. "example.test/xstd/def"
	"example.test/xstd/hold"
	"fmt"
	"net/url"
	"sync/atomic"
	"time"
)

type impl struct{ calls int }

func (*impl) M(fn func(*bytes.Buffer, *atomic.Pointer[Loc], url.Values) json.RawMessage, m map[time.Month]*url.URL) string {
	var p atomic.Pointer[Loc]
	p.Store(&Loc{8})
	return string(fn(bytes.NewBufferString("b"), &p, url.Values{"q": {"1"}})) + m[time.May].Host
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
