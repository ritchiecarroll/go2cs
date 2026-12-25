// Package lib exports crypto/mlkem's test shape: generic functions whose second type parameter is constrained by a
// generic interface over the first.
package lib

import "fmt"

type Key interface {
	Bytes() []byte
	Seal(text string) string
}

type KeyHolder[E Key] interface {
	ID() string
	Key() E
}

// RoundTrip names E and D only inside function types.
func RoundTrip[E Key, D KeyHolder[E]](generate func() (D, error), parse func([]byte) (E, error)) {
	d, err := generate()
	if err != nil {
		fmt.Println(err)
		return
	}
	e, err := parse(d.Key().Bytes())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(d.ID(), d.Key().Seal("held"), e.Seal("parsed"), string(e.Bytes()))
}

// Describe takes the holder itself.
func Describe[E Key, D KeyHolder[E]](d D) string {
	return d.ID() + ": " + d.Key().Seal("direct")
}

// Same reports whether the holder holds this very key.
func Same[E Key, D KeyHolder[E]](d D, e E) bool {
	return any(d.Key()) == any(e)
}
