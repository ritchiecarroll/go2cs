package lib

type Zeroer interface{ IsZero() bool }

type Hidden interface {
	IsZero() bool
	hidden() int
}

type Impl struct{ N int }

func (i Impl) IsZero() bool { return i.N == 0 }

func (i Impl) hidden() int { return i.N }

type Wide interface {
	Zeroer
	String() string
}
