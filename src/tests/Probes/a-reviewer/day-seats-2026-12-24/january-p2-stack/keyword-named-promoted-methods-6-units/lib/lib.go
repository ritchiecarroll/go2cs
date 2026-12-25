// Package lib has an interface whose unexported methods are named as C# keywords are.
package lib

type Marked interface {
	sealed()
	lock() string
	Text() string
}

type Mark struct{ S string }

func (Mark) sealed()        {}
func (m Mark) lock() string { return "lib.lock(" + m.S + ")" }
func (m Mark) Text() string { return "text " + m.S }

func Lock(m Marked) string { return m.lock() }

func Is(v any) bool { _, ok := v.(Marked); return ok }
