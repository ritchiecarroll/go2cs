package lib

type Gate interface {
	Name() string
	lock() string
	event() string
}

type Door struct{ N string }

func (d Door) Name() string  { return d.N }
func (d Door) lock() string  { return d.N + ".lock" }
func (d Door) event() string { return d.N + ".event" }

type Holds struct{ Gate }

// A generic struct holds the interface.
type Box[T any] struct {
	Gate
	V T
}
type OverBox[T any] struct{ *Box[T] }

// DoorFirst has a door at depth 1 and the interface at depth 2: Go selects the door.
type Deep struct{ Gate }
type DoorFirst struct {
	Door
	*Deep
}
type PtrDoorFirst struct{ *DoorFirst }

// Named is defined over Holds, so it keeps the field and its methods.
type Named Holds
type OverNamed struct{ *Named }

func Use(g Gate) string { return g.Name() + " " + g.lock() + " " + g.event() }
