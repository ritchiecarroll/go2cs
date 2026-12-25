package lib

type Namer interface{ Name() string }

type Item struct{ N int }

func (i Item) Name() string { return "lib item" }

var Hidden = struct {
	Namer
	id int
}{Item{1}, 4}

var Shown = struct {
	Namer
	ID int
}{Item{1}, 5}

type Holder struct {
	Part struct {
		Namer
		n int
	}
}

func New() Holder {
	var h Holder
	h.Part.Namer = Item{3}
	return h
}
