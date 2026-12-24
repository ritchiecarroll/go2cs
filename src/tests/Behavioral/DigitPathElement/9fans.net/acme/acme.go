// Package acme stands below a dotted element that starts with a digit, as 9fans.net/go/acme does.
package acme

import "DigitPathElement/42wim/httpsig"

type Window struct {
	httpsig.Signer
	Title string
}

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func Open(title string) *Window { return &Window{httpsig.New("acme"), title} }

func (w *Window) String() string { return "window " + w.Title }
