package def

type Data struct{ N int }

func (d Data) M() int { return d.N }

type Name struct{ Data }

type I interface {
	M(fn func(Name) Data, m map[Data]Name) int
}
