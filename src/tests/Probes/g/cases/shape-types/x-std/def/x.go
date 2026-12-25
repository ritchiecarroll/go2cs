package def

import (
	"bytes"
	"encoding/json"
	"net/url"
	"sync/atomic"
	"time"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(*bytes.Buffer, *atomic.Pointer[Loc], url.Values) json.RawMessage, m map[time.Month]*url.URL) string
}
