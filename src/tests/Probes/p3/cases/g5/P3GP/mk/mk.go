// Package mk hands out values of two packages called stats.
package mk

import (
	"P3GP/one/stats"
	two "P3GP/two/stats"
)

type Conn interface {
	Recorder() two.Recorder
	Take(g two.Gauge, rest ...two.Fixed) int
	Many() []two.Gauge
	Table() map[string]*two.Gauge
	Fn() func(two.Gauge) two.Recorder
	Pair() (two.Fixed, two.Recorder)
	Boxed() two.Box[two.Fixed]
	Arr() [2]two.Fixed
	Ch() chan two.Fixed
	Named() two.Fn
	Close() string
}

type impl struct{}

func (impl) Recorder() two.Recorder { return two.Fixed(42) }
func (impl) Take(g two.Gauge, rest ...two.Fixed) int {
	n := g.V
	for _, r := range rest {
		n += int(r)
	}
	return n
}
func (impl) Many() []two.Gauge            { return []two.Gauge{{V: 1}, {V: 2}} }
func (impl) Table() map[string]*two.Gauge { return map[string]*two.Gauge{"a": {V: 3}} }
func (impl) Fn() func(two.Gauge) two.Recorder {
	return func(g two.Gauge) two.Recorder { return two.Fixed(g.V) }
}
func (impl) Pair() (two.Fixed, two.Recorder) { return 5, two.Fixed(6) }
func (impl) Boxed() two.Box[two.Fixed]       { return two.Box[two.Fixed]{V: 7} }
func (impl) Arr() [2]two.Fixed               { return [2]two.Fixed{8, 9} }
func (impl) Ch() chan two.Fixed              { return make(chan two.Fixed, 4) }
func (impl) Named() two.Fn                   { return func(g two.Gauge) two.Recorder { return two.Fixed(g.V + 1) } }
func (impl) Close() string                   { return "impl" }

func New() Conn { return impl{} }

type Holder struct{ G two.Gauge }

func (h Holder) Get() two.Gauge   { return h.G }
func (h *Holder) Set(g two.Gauge) { h.G = g }

func NewGauge() two.Gauge { return two.Gauge{V: 11} }
func NewFixed() two.Fixed { return 12 }
func Rec() two.Recorder   { return two.Fixed(13) }

// OneHolder has a method that names a type of one/stats.
type OneHolder struct{ T string }

func (o OneHolder) H() stats.Handler { return stats.Tagged(o.T) }

// Mixed names a type of each package in one method.
type Mixed interface {
	Mix(h stats.Handler) two.Recorder
	Back(r two.Recorder) stats.Handler
	Other() string
}

type mixed struct{}

func (mixed) Mix(h stats.Handler) two.Recorder  { return two.Fixed(len(h.Tag())) }
func (mixed) Back(r two.Recorder) stats.Handler { return stats.Tagged(string(rune('a' + r.Count()))) }
func (mixed) Other() string                     { return "mixed" }

func NewMixed() Mixed { return mixed{} }
