// Package sevenzip: both of its path elements start with a digit.
package sevenzip

import (
	bond "P3DA/lib/007"
	"P3DA/lib/42wim/sig"
)

type Reader struct {
	Keys  []sig.Key
	Agent bond.Agent
}

func Open(n int) *Reader {
	r := &Reader{Agent: bond.Agent(n)}
	for i := range n {
		r.Keys = append(r.Keys, sig.Key{ID: string(rune('a' + i))})
	}
	return r
}

func (r *Reader) Sign(msg string) string { return r.Agent.Sign(msg) + "!" }
