package lib

type inner struct{ n int }

func (i inner) Plain() int                   { return i.n }
func (i inner) Anon() struct{ X int }        { return struct{ X int }{i.n} }
func (i *inner) AnonP(x struct{ Y int }) int { i.n += x.Y; return i.n }

type Outer struct{ inner }
