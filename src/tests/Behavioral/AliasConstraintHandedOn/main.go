// A generic function hands its slice on where one of the two constraints is an alias of an interface without a name: embedded in the
// other, embedding it, or its methods written out in the other. Each function has the caller's slice, for values and for pointers,
// in a program and in a library, and sees what is stored in it during the call.
package main

import (
	"fmt"

	"AliasConstraintHandedOn/lib"
)

type user struct{ id int }

func (u *user) ID() int         { return u.id }
func (u *user) Message() string { return fmt.Sprint("u", u.id) }

type val int

func (u *user) String() string { return "S" + u.Message() }
func (v val) String() string   { return "S" + v.Message() }
func (v val) ID() int          { return int(v) }
func (v val) Message() string  { return fmt.Sprint("v", int(v)) }

type speaker = interface{ Message() string }
type person interface {
	speaker
	ID() int
}
type wide = interface {
	person
	fmt.Stringer
}

func say[S speaker](xs []S) (r string) {
	for _, x := range xs {
		r += x.Message() + " "
	}
	return
}
func each[P person](ps []P) (r string) {
	for _, p := range ps {
		r += p.Message() + "/"
	}
	return
}
func people[P person](ps []P) string { return fmt.Sprint(ps[0].ID(), " ", say(ps)) }
func under[W wide](ws []W) string    { return fmt.Sprint(ws[0].String(), " ", each(ws)) }

func watch[P person](ps []P, f func()) string {
	f()
	return ps[0].Message()
}

func pass[M lib.Again](xs []M, f func()) string {
	f()
	return lib.Join(xs)
}

// written does not embed speaker, and only values reach it.
func written[E lib.Spelled](xs []E, f func()) string {
	s := say(xs)
	f()
	return s + say(xs)
}
func (v val) Get() int               { return int(v) }
func (u *user) Get() string          { return "g" + u.Message() }
func one[H lib.Holder[int]](h H) int { return lib.Get([]H{h, h}, func() {}) }

func main() {
	us, vs := []*user{{1}, {2}}, []val{3, 4}
	fmt.Println(people(us), people(vs), people([]person{us[1], vs[1]}))
	fmt.Println(under(us), under(vs))
	fmt.Println(lib.List(us), lib.List(vs), lib.List([]lib.Entity{vs[0], us[0]}))
	fmt.Println(lib.Two(us), lib.Two(vs))
	fmt.Println(lib.Aliased(us), lib.Aliased(vs))
	fmt.Println(lib.Join(us), lib.Names(us))
	fmt.Println(lib.Watch(us, func() { us[0] = &user{7} }), watch(us, func() { us[0] = &user{8} }))
	fmt.Println(pass(us, func() { us[1] = &user{9} }), pass(vs, func() { vs[1] = 5 }), written(vs, func() { vs[0] = 6 }))
	fmt.Println(lib.Written(us, func() { us[0] = &user{10} }), lib.Written(vs, func() { vs[0] = 7 }))
	fmt.Println(lib.Get(us, func() { us[1] = us[0] }), lib.Get(vs, func() { vs[1] = 8 }), one(vs[0]))
	ms := []lib.Messager{us[0], vs[0]}
	fmt.Println(lib.Join(ms), say(ms), pass(ms, func() { ms[0] = vs[1] }))
}
