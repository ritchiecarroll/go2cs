// P3I9 is crypto/mlkem's test shape where the generic interface carries a witness: one of its methods names a generic
// struct whose own methods call the element's.
package main

import "fmt"

type key interface {
	Bytes() []byte
}

type box[E key] struct{ e E }

func (b box[E]) Show() string { return "box " + string(b.e.Bytes()) }

type keyHolder[E key] interface {
	ID() string
	Key() E
	Box() box[E]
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
	fmt.Println(d.ID(), string(d.Key().Bytes()), string(e.Bytes()), d.Box().Show())
}

type smallKey struct{ b []byte }

func (k *smallKey) Bytes() []byte { return k.b }

type smallHolder struct{ k smallKey }

func (h *smallHolder) ID() string          { return "smallHolder" }
func (h *smallHolder) Key() *smallKey      { return &h.k }
func (h *smallHolder) Box() box[*smallKey] { return box[*smallKey]{&h.k} }

type largeKey struct{ b []byte }

func (k *largeKey) Bytes() []byte { return k.b }

type largeHolder struct{ k largeKey }

func (h *largeHolder) ID() string          { return "largeHolder" }
func (h *largeHolder) Key() *largeKey      { return &h.k }
func (h *largeHolder) Box() box[*largeKey] { return box[*largeKey]{&h.k} }

func newSmall() (*smallHolder, error)        { return &smallHolder{smallKey{[]byte("s1")}}, nil }
func parseSmall(b []byte) (*smallKey, error) { return &smallKey{append(b, '+')}, nil }
func newLarge() (*largeHolder, error)        { return &largeHolder{largeKey{[]byte("l1")}}, nil }
func parseLarge(b []byte) (*largeKey, error) { return &largeKey{append(b, '*')}, nil }

func main() {
	roundTrip(newSmall, parseSmall)
	roundTrip(newLarge, parseLarge)
}
