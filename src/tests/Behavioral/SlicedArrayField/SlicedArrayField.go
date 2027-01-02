// A slice of an array that is a field, p.sum[:], is the field's own memory. Where the struct has no name and the array's type has one,
// the slice was one of a copy until the array had been used once, and what was written through it was lost.
package main

import "fmt"

type digest [4]byte

type blocks [2]digest

type block struct {
	n   int
	sum digest
}

// The field is named like a member of go2cs's own pointer type.
type entry struct{ Value digest }

type state = struct {
	n   int
	sum digest
}

type box[T any] struct{ p *T }

func fill(b []byte) {
	for i := range b {
		b[i] = byte(i + 1)
	}
}

func same[T any](p *T) *T { return p }

func (d *digest) mark() { d[3] = 9 }

func named() {
	p := new(block)
	fill(p.sum[:])

	all := map[string]*block{"a": {}}
	fill(all["a"].sum[1:])

	e := []*entry{{}}
	fill(e[0].Value[:2])
	copy(e[0].Value[2:], "ab")

	fmt.Println("named", p.sum, all["a"].sum, e[0].Value)
}

func unnamed() {
	p := new(struct {
		n   int
		sum digest
	})
	fill(p.sum[:])

	q := &struct{ sum digest }{}
	s := q.sum[:]
	fill(s)
	s[0] = 7

	all := map[string]*struct{ sum digest }{"a": {}}
	n := copy(all["a"].sum[1:3], "go")
	_ = append(all["a"].sum[:0], 5)

	st := make([]*state, 1)
	st[0] = new(state)
	fill(same(st[0]).sum[:])

	fmt.Println("unnamed", p.sum, q.sum, all["a"].sum, n, st[0].sum)
}

func nested() {
	p := &struct{ in block }{}
	fill(p.in.sum[:])

	q := &struct{ block }{}
	fill(q.sum[:3])
	q.sum.mark()

	r := &struct{ rows blocks }{}
	fill(r.rows[1][:])
	r.rows[0][2] = 8

	w := box[struct{ in state }]{new(struct{ in state })}
	fill(w.p.in.sum[:])
	before := w.p.in
	fill(w.p.in.sum[2:])

	fmt.Println("nested", p.in.sum, q.sum, r.rows, before.sum, w.p.in.sum)
}

func deferred() {
	p := new(struct{ sum digest })

	func() {
		defer fill(p.sum[:])
		fmt.Println("deferred", p.sum == digest{})
	}()

	fmt.Println("deferred", p.sum, p.sum == digest{1, 2, 3, 4})
}

// The address of a field behind the dereference of a call, &(*f()).in.sum, was the address of a copy's field where the struct's unnamed
// type stood at an earlier place too.
func addressed() {
	p := new(struct{ in state })
	sum := &(*same(p)).in.sum
	sum[1] = 6
	n := &(*same(p)).in.n
	*n = 5
	(*same(p)).in.sum.mark()

	p2 := new(struct{ in state })
	func() {
		sum := &(*same(p2)).in.sum
		sum[2] = 8
		n := &(*same(p2)).in.n
		*n = 3
	}()

	all := map[int]*struct{ in state }{1: p}
	fill((&(*all[1]).in.sum)[:1])

	fmt.Println("addressed", *p, *p2, sum == &p.in.sum)
}

func main() {
	named()
	unnamed()
	nested()
	deferred()
	addressed()
}
