// Package sub has interfaces that another package's types meet, one of them unnamed.
package sub

type Namer interface{ Name() string }

type Sealed interface {
	Name() string
	seal()
}

type Base struct{ N string }

func (b Base) Name() string { return b.N }
func (b Base) seal()        {}

type Holder struct {
	Plain   interface{ Name() string }
	Named   Namer
	Sealed  Sealed
	Any     any
	Readish interface {
		Read(p []byte) (int, error)
	}
}

func New(n string) *Holder { b := Base{n}; return &Holder{Plain: b, Named: b, Sealed: b, Any: b} }
