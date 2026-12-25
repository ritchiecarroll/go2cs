package lib

type joiner interface{ Get() int }
type j struct{ n int }

func (x j) Get() int { return x.n }

type opt struct{ m int }

func (o *opt) Err() error { return nil }

type Store struct {
	joiner
	*opt
	N int
}

func Make() Store { return Store{j{4}, &opt{1}, 1} }
