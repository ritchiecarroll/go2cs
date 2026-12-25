package lib

type Path struct{ From struct{ X, Y int } }

var origin struct{ X, Y int }

func (p Path) Start() struct{ X, Y int } { return p.From }

func New() Path { origin.X++; return Path{origin} }
