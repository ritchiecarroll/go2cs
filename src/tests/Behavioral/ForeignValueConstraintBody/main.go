// Program ForeignValueConstraintBody calls another package's generics whose bodies name their type parameter, with
// value types of that package and of a third one, under a method constraint and under comparable beside a method.
package main

import (
	"fmt"
	"math"
	"time"

	"ForeignValueConstraintBody/lib"
)

type own int

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type label func() string

func (l label) String() string { return "label " + l() }

func main() {
	fmt.Println(lib.Strings(time.Second, 2*time.Minute), lib.Strings(lib.ID(1)), lib.Strings(own(3)))
	fmt.Println(lib.Strings(lib.Namer(func() string { return "named" })), lib.Strings[time.Month]())
	fmt.Println(lib.Longest([]time.Duration{time.Second, 1500 * time.Millisecond, time.Hour}))

	fmt.Println(lib.Count(lib.ID(1), lib.ID(1), lib.ID(2)), lib.Count(time.Second, time.Second, time.Minute), lib.Count(own(1), 1))
	fmt.Println(lib.Count(lib.Point{X: 1}, lib.Point{Y: 1}, lib.Point{X: 1}), lib.Count(time.Unix(1, 0).UTC(), time.Unix(1, 0).UTC()))

	nan, zero := lib.Reading(math.NaN()), 0.0
	fmt.Println(lib.Count(nan, nan), lib.Count(lib.Reading(zero), lib.Reading(-zero)))

	fmt.Println(lib.Most([]time.Weekday{time.Monday, time.Friday, time.Friday}))
	fmt.Println(lib.Distinct([]time.Month{3, 1, 3}), lib.Distinct([]lib.ID{2, 2}), lib.Distinct([]lib.Reading{nan, nan}))

	last := lib.Last(time.Second, 90*time.Second)
	fmt.Println(last.Minutes(), lib.Last(lib.Point{X: 1}, lib.Point{Y: 2}).Y, lib.Last(own(1), own(2))+1)

	fmt.Println(lib.Spelled([]time.Duration{time.Second, 1500 * time.Millisecond}), lib.Spelled([]own{4}))
	fmt.Println(lib.IndexEqual([]lib.ID{1, 2}, 12), lib.IndexEqual([]time.Time{time.Unix(1, 0), time.Unix(2, 0).UTC()}, time.Unix(2, 0)))

	// The argument has the type argument's underlying type, so the call converts it.
	name := "a"
	next := func() string { name += "b"; return name }
	fmt.Println(lib.Strings[lib.Namer](func() string { return name }, next, lib.Namer(next)), lib.Strings[label](next), name)
	fmt.Println(lib.Strings[lib.Marks]([]int{1, 2}, nil), lib.Strings[lib.Pipe[string]](func(s string) string { return s }))

	forms()
}
