// Package other is a third assembly with one unexported type.
package other

type secret int

func (s secret) Twice() int { return int(s) * 2 }

func Secret() any { return secret(7) }

type Open struct{ X int }
