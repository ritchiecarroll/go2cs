package lib

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Holder[S Labeler] struct{ L []S }

func (h Holder[S]) First() string { return h.L[0].Label() }

type Alias[S Labeler] = Holder[S]

type Index[S Labeler] = map[string]*Holder[S]

func ViaAlias[S Both](x S) any { return Alias[S]{[]S{x}} }

func ViaIndex[S Both](x S) any { return Index[S]{"k": {[]S{x}}} }
