package libh

type Getter[T any] interface {
	Get() T
	Name() string
}

type hidden struct{ n int }

type getHidden struct{ h hidden }

func (g getHidden) Get() hidden  { return g.h }
func (g getHidden) Name() string { return "getHidden" }

// Holds embeds an interface over a type other packages cannot name.
type Holds struct{ Getter[hidden] }

func NewHolds() Holds { return Holds{getHidden{hidden{3}}} }
