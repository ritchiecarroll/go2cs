package main

import (
	"errors"
	"fmt"

	"ErrorConstraintEmbedAndClosure/lib"
)

type failure interface{ error }

type ptrErr struct{ s string }

func (p *ptrErr) Error() string { return p.s }

type valErr struct{ s string }

func (v valErr) Error() string { return v.s }

func in[E failure](f func() E, x any) bool {
	t := func() bool { _, ok := x.(E); return ok }
	return t()
}

func kept[E error](x any) func() (E, bool) {
	return func() (E, bool) { e, ok := x.(E); return e, ok }
}

func deferred[E error](x any) (ok bool) {
	defer func() { _, ok = x.(E) }()
	return false
}

func closures() {
	values := []any{&ptrErr{"p"}, valErr{"v"}, &valErr{"pv"}, &wrapErr{errors.New("e")}, wrapErr{errors.New("ev")}, errors.New("plain"), 7, nil, (*ptrErr)(nil)}
	for i, x := range values {
		fmt.Println(i, in[*ptrErr](nil, x), in[valErr](nil, x), in[*wrapErr](nil, x), in[wrapErr](nil, x), in[error](nil, x))
		fmt.Println(i, lib.In[*ptrErr](nil, x), lib.In[valErr](nil, x), lib.In[*wrapErr](nil, x), lib.In[wrapErr](nil, x), lib.In[error](nil, x))
		_, a := lib.Named[*ptrErr](nil, x)
		_, b := lib.Named[*wrapErr](nil, x)
		_, c := kept[*ptrErr](x)()
		_, d := kept[*wrapErr](x)()
		fmt.Println(i, a, b, c, d, deferred[*ptrErr](x), deferred[*wrapErr](x))
		if i < 8 {
			fmt.Println(i, lib.Deep[*ptrErr](nil, x), lib.Deep[*wrapErr](nil, x), lib.Deep[valErr](nil, x))
		}
	}
}
