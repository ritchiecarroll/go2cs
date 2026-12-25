// Package lib has an interface with an unexported method m, reached below an unexported embed.
package lib

type I interface {
	m() string
	Pub() string
}

type OnlyM interface{ m() string }

type impl struct{ s string }

func (i impl) m() string   { return "lib.m(" + i.s + ")" }
func (i impl) Pub() string { return "lib.Pub(" + i.s + ")" }

type inner struct{ I }

type Outer struct{ inner }

type other struct{ I }

type Other struct{ other }

func NewOuter(s string) Outer { return Outer{inner{impl{s}}} }
func NewOther(s string) Other { return Other{other{impl{s}}} }
func New(s string) I          { return impl{s} }

func CallM(i I) string { return i.m() }

func IsI(v any) bool { _, ok := v.(I); return ok }

func Ask(v any) string {
	switch x := v.(type) {
	case I:
		return "I:" + x.m()
	case OnlyM:
		return "M:" + x.m()
	}
	return "-"
}
