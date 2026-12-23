// Package conn declares interfaces whose methods name types of two packages called stats.
package conn

import (
	nextstats "TransitiveImportNameCollision/next/stats"
	"TransitiveImportNameCollision/old/stats"
)

type Conn interface {
	Handler() stats.Handler
	Recorder() nextstats.Recorder
	Close() string
}

type Counter interface {
	Recorder() nextstats.Recorder
	Close() string
}

type impl struct{}

func (impl) Handler() stats.Handler       { return stats.Tagged("handler") }
func (impl) Recorder() nextstats.Recorder { return nextstats.Fixed(42) }

func (impl) Close() string { return "impl" }

func New() Conn           { return impl{} }
func NewCounter() Counter { return impl{} }
