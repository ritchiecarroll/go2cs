// Package stats shares its name with next/stats.
package stats

type Handler interface{ Tag() string }

type Tagged string

func (t Tagged) Tag() string { return "old " + string(t) }
