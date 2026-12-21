// Package lib holds the cross-package shapes of a method expression whose method an embedded interface promotes.
package lib

type namer interface {
	Name() string
	Greet(to string) string
}

// Namer is the exported twin of namer.
type Namer interface {
	Name() string
	Greet(to string) string
}

type impl struct{ n string }

func (i impl) Name() string           { return i.n }
func (i impl) Greet(to string) string { return i.n + " greets " + to }

// Hidden promotes through its own unexported interface embed (atlas class #9).
type Hidden struct{ namer }

type holder struct{ namer }

// Deep reaches the unexported interface through an unexported struct embed first (P3's SF1 shape).
type Deep struct{ holder }

type mid struct{ Namer }

// Open reaches an EXPORTED interface through an unexported struct embed.
type Open struct{ mid }

// Shown embeds the exported interface directly.
type Shown struct{ Namer }

func NewHidden(n string) Hidden { return Hidden{impl{n}} }
func NewDeep(n string) Deep     { return Deep{holder{impl{n}}} }
func NewOpen(n string) Open     { return Open{mid{impl{n}}} }
func NewShown(n string) Shown   { return Shown{impl{n}} }
