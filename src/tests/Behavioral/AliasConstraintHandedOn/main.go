// A generic function hands its slice on where one of the two constraints is an alias of an interface without a name, embedded in or embedding the other. No witness
// is written for such a constraint, so the functions that are joined by the hand-over keep their C# constraints, in a program and
// in a library, for values and for pointers. A function beside them still has the caller's slice.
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

func main() {
	us, vs := []*user{{1}, {2}}, []val{3, 4}
	fmt.Println(people(us), people(vs), people([]person{us[1], vs[1]}))
	fmt.Println(under(us), under(vs))
	fmt.Println(lib.List(us), lib.List(vs), lib.List([]lib.Entity{vs[0], us[0]}))
	fmt.Println(lib.Two(us), lib.Two(vs))
	fmt.Println(lib.Aliased(us), lib.Aliased(vs))
	fmt.Println(lib.Join(us), lib.Names(us))
	fmt.Println(lib.Watch(us, func() { us[0] = &user{7} }), watch(us, func() { us[0] = &user{8} }))
}
