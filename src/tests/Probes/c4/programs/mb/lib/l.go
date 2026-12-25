package lib

type joiner interface {
	Join(p ...string) string
	Get() int
}
type j struct{ n int }

func (x j) Join(p ...string) string { return p[0] }
func (x j) Get() int                { return x.n }

type Store struct {
	joiner
	N int
}

func Make() Store { return Store{j{4}, 1} }
