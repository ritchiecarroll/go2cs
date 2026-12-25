// Package lib2 holds an exported struct over an unexported interface embed, which lib embeds through a hidden
// struct of its own: a promotion chain that crosses two packages.
package lib2

type decI interface{ Decode() string }

type dec2 string

func (d dec2) Decode() string { return "chained " + string(d) }

// Inner is exported over the unexported interface decI.
type Inner struct{ decI }

func NewInner(s string) Inner { return Inner{dec2(s)} }
