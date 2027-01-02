package lib

type Namer interface{ Who() string }
type Num struct{ S string }

func (n Num) Who() string { return "Num " + n.S }

type Sealed interface{ who() string }
type Impl struct{ S string }

func (i Impl) who() string { return "impl " + i.S }

func Call(s Sealed) string { return s.who() }
func Who(n Namer) string   { return n.Who() }

type Q struct{ Who string }
type U struct {
	Namer
	Q Q
}
type P struct {
	Namer
	Q *Q
}

type Plain struct{ Namer }
