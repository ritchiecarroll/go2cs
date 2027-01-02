package main

import (
	"fmt"

	"WitnessTypeOwnConstraint/lib"
	"WitnessTypeOwnConstraint/models"
)

type creator[T any] interface {
	Create(lib.Event[T]) bool
	Update(lib.Event[T]) bool
}

// promotedLower calls what lib's generic structs promote where the type parameter has a name in lower case.
func promotedLower() {
	named := lib.IDPredicate{}
	e := lib.Event[lib.HasID]{Obj: models.Tag{Name: "v1"}}
	fmt.Println(named.Create(e), named.Update(e))
	named.CreateFunc = func(e lib.Event[lib.HasID]) bool { return e.Obj.ID() == "none" }
	create := named.Create
	fmt.Println(create(e), creator[lib.HasID](named).Create(e))

	numbers := lib.Any[int]{}
	numbers.Record(1, 2).Record(3)
	last, ok := numbers.Last(-1)
	fmt.Println(last, ok, numbers.Update(lib.Event[int]{}), numbers.Funcs.Update(lib.Event[int]{}))

	lists := lib.Lists[string]{}
	lists.Record([]string{"a"}, []string{"b", "c"})
	fmt.Println(lists.Last(nil))

	n := 7
	held := lib.Held[string, int]{Any: &lib.Any[map[string]*int]{}}
	held.Record(map[string]*int{"n": &n})
	m, ok := held.Last(nil)
	fmt.Println(*m["n"], ok, held.Create(lib.Event[map[string]*int]{}))

	var c creator[map[string]*int] = held
	fmt.Println(c.Create(lib.Event[map[string]*int]{}), c.Update(lib.Event[map[string]*int]{}))

	fmt.Println(lib.Concealed[int]{It: 1}.Count())
}
