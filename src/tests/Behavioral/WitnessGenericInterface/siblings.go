package main

import "fmt"

// key and keyHolder are crypto/mlkem's test shape: a function whose second parameter's constraint is a generic
// interface over the first, called at two pointers.
type key interface {
	Bytes() []byte
	Seal(text string) string
}

type keyHolder[E key] interface {
	ID() string
	Key() E
}

func roundTrip[E key, D keyHolder[E]](generate func() (D, error), parse func([]byte) (E, error)) {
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

type smallKey struct{ b []byte }

func (k *smallKey) Bytes() []byte           { return k.b }
func (k *smallKey) Seal(text string) string { return "small " + text + " " + string(k.b) }

type smallHolder struct{ k smallKey }

func (h *smallHolder) ID() string     { return "smallHolder" }
func (h *smallHolder) Key() *smallKey { return &h.k }

type largeKey struct{ b []byte }

func (k *largeKey) Bytes() []byte           { return k.b }
func (k *largeKey) Seal(text string) string { return "large " + text + " " + string(k.b) }

type largeHolder struct{ k largeKey }

func (h *largeHolder) ID() string     { return "largeHolder" }
func (h *largeHolder) Key() *largeKey { return &h.k }

func newSmall() (*smallHolder, error)        { return &smallHolder{smallKey{[]byte("s1")}}, nil }
func parseSmall(b []byte) (*smallKey, error) { return &smallKey{append(b, '+')}, nil }
func newLarge() (*largeHolder, error)        { return &largeHolder{largeKey{[]byte("l1")}}, nil }
func parseLarge(b []byte) (*largeKey, error) { return &largeKey{append(b, '*')}, nil }

func siblings() {
	roundTrip(newSmall, parseSmall)
	roundTrip(newLarge, parseLarge)
}
