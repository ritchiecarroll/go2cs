package lib

type Stringer interface {
	String() string
}

type Kind string

func (k Kind) String() string { return "kind:" + string(k) }

func Show[T Stringer](t T) string { return t.String() }

func Own() string { return Show(Kind("own")) }
