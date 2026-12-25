package lib

type Namer interface{ Who() string }
type Both interface {
	Who() string
	Tag() string
}
type Num struct{ S string }

func (n Num) Who() string { return "Num.Who " + n.S }
func (n Num) Tag() string { return "Num.Tag " + n.S }
