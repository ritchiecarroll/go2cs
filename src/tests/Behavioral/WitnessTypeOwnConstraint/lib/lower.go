package lib

// The type parameters of this file have names in lower case, as the `object` of controller-runtime's predicates.

type Event[object any] struct{ Obj object }

type Funcs[object any] struct {
	CreateFunc func(Event[object]) bool
	Seen       []object
}

func (f Funcs[object]) Create(e Event[object]) bool {
	return f.CreateFunc == nil || f.CreateFunc(e)
}

func (f Funcs[object]) Update(e Event[object]) bool { return true }

func (f Funcs[object]) Last(none object) (object, bool) {
	if len(f.Seen) == 0 {
		return none, false
	}
	return f.Seen[len(f.Seen)-1], true
}

func (f *Funcs[object]) Record(items ...object) *Funcs[object] {
	f.Seen = append(f.Seen, items...)
	return f
}

// Any promotes over its parameter as it is, by value.
type Any[object any] struct{ Funcs[object] }

func (Any[object]) Update(e Event[object]) bool { return false }

// Named takes a witness of its parameter.
type Named[object HasID] struct{ Funcs[object] }

func (Named[object]) Update(e Event[object]) bool { return e.Obj.ID() != "" }

// Lists and Held promote over a type made from the parameter, and over the parameter below a pointer.
type Lists[item any] struct{ Funcs[[]item] }

type Held[key comparable, item any] struct{ *Any[map[key]*item] }

type IDPredicate = Named[HasID]

// Concealed promotes over a type of this package that no other can name.
type Concealed[item any] struct {
	Funcs[secret]
	It item
}

func (c Concealed[item]) Count() int {
	last, ok := c.Last(secret{"none"})
	if ok || last.n != "none" {
		return -1
	}
	return len(c.Seen)
}
