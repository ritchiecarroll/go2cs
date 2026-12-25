package hold

import (
	"bytes"
	"encoding/json"
	. "example.test/xstd/def"
	"fmt"
	"net/url"
	"sync/atomic"
	"time"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(b *bytes.Buffer, p *atomic.Pointer[Loc], v url.Values) json.RawMessage {
		return json.RawMessage(fmt.Sprint(b.String(), p.Load().N, v.Encode()))
	}, map[time.Month]*url.URL{time.May: {Host: "h"}}))
}
