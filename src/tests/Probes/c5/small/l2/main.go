package main

import (
	"fmt"

	"example.com/l2/bo"
)

type Resp struct{ Code int }
type API struct{ b bo.BackOff }

type fixed int

func (f fixed) Next() int { return int(f) }

func (a *API) withRetry(f func() (*Resp, error)) (*Resp, error) {
	return bo.Retry(f, a.b)
}

func (a *API) lit() (*Resp, error) {
	return bo.Retry(func() (*Resp, error) {
		r, err := a.withRetry(func() (*Resp, error) { return &Resp{2}, nil })
		if err != nil {
			return nil, fmt.Errorf("x %w", err)
		}
		return r, err
	}, a.b)
}

func main() {
	a := &API{fixed(1)}
	r, err := a.withRetry(func() (*Resp, error) { return &Resp{1}, nil })
	fmt.Println(r.Code, err)
	r, err = a.lit()
	fmt.Println(r.Code, err)
}
