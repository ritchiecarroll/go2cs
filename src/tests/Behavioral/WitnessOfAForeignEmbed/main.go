// A constraint embeds an interface of another package (fmt.Stringer, error), and a generic function under it hands its slice,
// or its element, on to one under the embedded interface alone: in one package, in a library, through an interface between
// the two that has no function of its own (net.Error, which embeds error), and from a method of a generic type.
package main

import (
	"fmt"

	"WitnessOfAForeignEmbed/deep"
	"WitnessOfAForeignEmbed/lib"
)

type user struct{ id int }

func (u *user) String() string { return fmt.Sprint("u", u.id) }
func (u *user) ID() int        { return u.id }

type val int

func (v val) String() string { return "v" }
func (v val) ID() int        { return int(v) }

type fail struct{ n int }

func (f *fail) Error() string   { return fmt.Sprint("f", f.n) }
func (f *fail) Code() int       { return f.n }
func (f *fail) Timeout() bool   { return f.n > 1 }
func (f *fail) Temporary() bool { return false }

type item struct {
	user
	name string
}

func (i *item) Title() string { return "T" + i.name }
func (i *item) Show() string  { return "S" + i.name }
func (i *item) Held() int     { return len(i.name) }

// A program's own constraints, both of other packages: neither package publishes them.
func titles[T deep.Titled](xs []T) string { return xs[0].Title() + lib.Join(xs, "/") + own(xs) }
func own[S fmt.Stringer](xs []S) string   { return fmt.Sprint(len(xs), xs[0].String()) }

type both interface {
	lib.Entity
	Show() string
}

func shows[B both](xs []B) string { return xs[0].Show() + own(xs) + lib.List(xs) + deep.Show(xs) }

type entity interface {
	ID() int
	fmt.Stringer
}
type failure interface {
	error
	Code() int
}
type named interface{ Name() string }
type person interface {
	named
	ID() int
}

func (u *user) Name() string { return fmt.Sprint("n", u.id) }

func strs[S fmt.Stringer](xs []S) (r string) {
	for _, x := range xs {
		r += x.String() + " "
	}
	return
}
func one[S fmt.Stringer](x S) string      { return x.String() }
func many[S fmt.Stringer](xs ...S) string { return strs(xs) }
func errs[E error](es []E) (r string) {
	for _, e := range es {
		r += e.Error() + " "
	}
	return
}
func names[N named](ns []N) (r string) {
	for _, n := range ns {
		r += n.Name() + " "
	}
	return
}
func list[E entity](xs []E) string {
	return fmt.Sprint(xs[0].ID(), " ", strs(xs), many(xs...), one(xs[1]), many(xs[1], xs[0]))
}
func fails[F failure](fs []F) string { return fmt.Sprint(fs[0].Code(), " ", errs(fs)) }
func people[P person](ps []P) string { return fmt.Sprint(ps[0].ID(), " ", names(ps)) }

func onePackage() {
	us := []*user{{1}, {2}}
	fmt.Println(list(us))
	fmt.Println(fails([]*fail{{1}, {2}}))
	fmt.Println(people(us))
	fmt.Println(list([]val{3, 4}), list([]entity{val(5), us[0]}))
}

func main() {
	onePackage()
	us := []*user{{1}, {2}}
	fmt.Println(lib.List(us), lib.List([]val{3}), lib.List([]lib.Entity{val(4), us[0]}))
	fmt.Println((&lib.Store[*user]{}).Add(us...), (&lib.Store[val]{}).Add(5, 6))
	fs := []*fail{{2}, {1}}
	fmt.Println(lib.Failures(fs), fs[0].n, lib.Net(fs))
	is := []*item{{user{7}, "a"}, {user{8}, "bb"}, {user{9}, "c"}}
	fmt.Println(lib.Items(is), is[2] == is[0])
	fmt.Println(titles(is), shows(is))
	f := lib.List[*user]
	fmt.Println(f(us))
}
