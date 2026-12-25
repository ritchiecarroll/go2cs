// Package stats shares its name with one/stats.
package stats

import "fmt"

type Recorder interface{ Count() int }

type Fixed int

func (f Fixed) Count() int { return int(f) }

type Gauge struct{ V int }

func (g Gauge) String() string { return fmt.Sprintf("gauge(%d)", g.V) }
func (g *Gauge) Bump()         { g.V++ }

type Box[T any] struct{ V T }

type Alias = Gauge

type Fn func(Gauge) Recorder
