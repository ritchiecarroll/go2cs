package lib

type Marshaler interface{ Marshal() string }

type values[T any, P interface {
	*T
	Marshaler
}] []T

func (os values[T, P]) Each() string {
	s := ""
	for i := range os {
		var p P = &os[i]
		s += p.Marshal()
	}
	return s
}

type Lister interface{ Each() string }

func Values[T any, P interface {
	*T
	Marshaler
}](vs []T) Lister {
	return values[T, P](vs)
}
