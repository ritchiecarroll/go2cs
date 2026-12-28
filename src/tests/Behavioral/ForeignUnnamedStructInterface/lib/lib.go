package lib

// Common and Value give their methods to the unnamed structs that embed them.
type Common struct{ Type string }

func (c *Common) Kind() string    { return c.Type }
func (c *Common) Rename(s string) { c.Type = s }
func (c *Common) String() string  { return "<" + c.Type + ">" }

type Value struct{ N int }

func (v Value) Num() int      { return v.N }
func (v Value) Error() string { return "value error" }

type Doc struct {
	Part *struct {
		Common
		Year string
	}
	Val struct {
		Value
		S string
	}
	List []*struct {
		*Common
		Deep *struct {
			Common
			Size int
		}
	}
	One []*struct {
		Common
		Two []*struct {
			Common
			Three []*struct {
				Common
				Four []*struct {
					Common
					Leaf int
				}
			}
		}
	}
}

func New() *Doc {
	d := &Doc{Part: &struct {
		Common
		Year string
	}{Common{"part"}, "y"}}
	d.Val.N = 7
	d.List = append(d.List, &struct {
		*Common
		Deep *struct {
			Common
			Size int
		}
	}{Common: &Common{"listed"}, Deep: &struct {
		Common
		Size int
	}{Common{"deep"}, 3}})
	d.One = make([]*struct {
		Common
		Two []*struct {
			Common
			Three []*struct {
				Common
				Four []*struct {
					Common
					Leaf int
				}
			}
		}
	}, 1)
	fill(&d.One[0]).Type = "one"
	one := d.One[0]
	one.Two = append(one.Two, nil)
	fill(&one.Two[0]).Type = "two"
	two := one.Two[0]
	two.Three = append(two.Three, nil)
	fill(&two.Three[0]).Type = "three"
	three := two.Three[0]
	three.Four = append(three.Four, nil)
	fill(&three.Four[0]).Type = "four"
	return d
}

// fill makes the struct that p's variable points to.
func fill[T any](p **T) *T {
	*p = new(T)
	return *p
}

// Part returns this package's own conversion of the pointer.
func Part(d *Doc) any { return d.Part }

type Namer interface{ Name() string }

type Item struct{}

func (Item) Name() string { return "item" }

type Label struct{ Text string }

func (l *Label) Name() string { return l.Text }

// Shown implements Namer in this package already, and Own is this package's conversion of Ptr.
var Shown = struct{ Namer }{Item{}}

var Ptr = &struct {
	Label
	N int
}{Label{"label"}, 1}

var Own Namer = Ptr

// OverPart and OverVal take a func over the unnamed structs, with a defined func type's constraint.
func OverPart[F ~func(*struct {
	Common
	Year string
}) string](f F, d *Doc) string {
	return f(d.Part)
}

func OverVal[F ~func(struct {
	Value
	S string
}) int](f F, d *Doc) int {
	return f(d.Val)
}
