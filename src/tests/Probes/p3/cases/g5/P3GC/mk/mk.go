package mk

import (
	one "P3GC/one/stats"
	two "P3GC/two/stats"
)

func NewGauge() two.Gauge     { return two.Gauge{V: 2} }
func NewCounter() one.Counter { return one.Counter{N: 1} }
func Rec() two.Recorder       { return two.Gauge{V: 3} }
func Shared() two.Shared      { return two.Shared{T: 4} }
