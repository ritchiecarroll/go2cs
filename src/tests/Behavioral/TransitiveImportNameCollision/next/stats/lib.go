// Package stats shares its name with old/stats.
package stats

type Recorder interface{ Count() int }

type Fixed int

func (f Fixed) Count() int { return int(f) }
