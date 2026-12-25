package lib

type Val interface {
	Eq(o Val) Val
	Name() string
}

type Alias = Val

type Unknown struct{ ids []int }

func (u *Unknown) Name() string { return "unknown" }
