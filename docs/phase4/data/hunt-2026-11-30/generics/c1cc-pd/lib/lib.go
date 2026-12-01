package lib

type Stringer interface {
	~string
	String() string
}

type Kind string

func (k Kind) String() string { return "kind:" + string(k) }

func Show[T Stringer](t T) string { return t.String() + "/" + string(t) + "/" + string(t[0]) }

func Own() string { return Show(Kind("own")) }
