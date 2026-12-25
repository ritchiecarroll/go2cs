// Package stats shares its name with two/stats.
package stats

type Handler interface{ Tag() string }

type Tagged string

func (t Tagged) Tag() string { return "one " + string(t) }

type Level int

func Value() int { return 1 }
