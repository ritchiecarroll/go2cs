// Review probe 5: a sealed interface met through an embed, in a type switch, errors.As, an
// interface to interface assertion, a slice and a map of the interface, and a generic constraint.
package main

import (
	"errors"
	"fmt"
	"sort"

	"go2cs/P3C5/lib"
)

type W struct {
	lib.V
	label string
}

type WP struct{ *lib.V }

type MyErr struct {
	*lib.E
	where string
}

type ValErr struct{ lib.E }

type S struct{ W }

func (s S) String() string { return "S!" }

func classify(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case lib.Failure:
		return "failure " + v.Error()
	case lib.Named:
		return "named " + v.Name()
	case lib.Sized:
		return "sized " + v.Name()
	case fmt.Stringer:
		return "stringer"
	default:
		return fmt.Sprintf("other %T", v)
	}
}

func fail(n int) error {
	if n == 0 {
		return nil
	}
	return fmt.Errorf("wrapped: %w", MyErr{&lib.E{C: n}, "here"})
}

func main() {
	w := W{lib.V{N: 3}, "w"}
	fmt.Println("01", classify(w), "|", classify(&w), "|", classify(WP{&lib.V{N: 4}}), "|", classify(S{w}), "|", classify(7))
	fmt.Println("02", lib.Describe(w), "|", lib.Describe(&w), "|", lib.Describe(WP{&lib.V{N: 4}}), "|", lib.Describe(S{w}), "|", lib.Describe(MyErr{&lib.E{C: 2}, ""}))

	var sized lib.Sized = w
	named, ok := sized.(lib.Named)
	fmt.Println("03", ok, named != nil, lib.AsNamed(sized), lib.AsNamed(&w), lib.AsNamed(WP{&lib.V{N: 9}}))
	stringer, ok := sized.(fmt.Stringer)
	fmt.Println("04", ok, stringer == nil)
	var boxed any = sized
	_, isW := boxed.(W)
	_, isNamed := boxed.(lib.Named)
	_, isFailure := boxed.(lib.Failure)
	fmt.Println("05", isW, isNamed, isFailure)

	err := fail(5)
	var failure lib.Failure
	fmt.Println("06", errors.As(err, &failure), failure != nil && lib.Code(failure) == 5, err)
	var mine MyErr
	fmt.Println("07", errors.As(err, &mine), mine.where, classify(errors.Unwrap(err)))
	var valErr error = &ValErr{lib.E{C: 8}}
	fmt.Println("08", errors.As(valErr, &failure), lib.Code(failure), classify(valErr), classify(ValErr{}))
	fmt.Println("09", errors.As(errors.New("plain"), &failure), fail(0) == nil)

	items := []lib.Sized{W{lib.V{N: 5}, "a"}, &W{lib.V{N: 1}, "b"}, WP{&lib.V{N: 3}}, lib.V{N: 2}}
	sort.Slice(items, func(i, j int) bool { return lib.SizeOf(items[i]) < lib.SizeOf(items[j]) })
	for _, item := range items {
		fmt.Print(item.Name(), ":", lib.AsNamed(item), " ")
	}
	fmt.Println()
	byName := map[string]lib.Named{}
	for _, item := range items {
		if n, ok := item.(lib.Named); ok {
			byName[n.Name()] = n
		}
	}
	fmt.Println("10", len(byName), byName["v5"] == lib.Named(W{lib.V{N: 5}, "a"}), byName["v5"] == lib.Named(W{lib.V{N: 5}, "z"}))

	fmt.Println("11", lib.Total(w, w), lib.Total(&w), lib.Total(WP{&lib.V{N: 6}}), lib.Total[lib.Sized](w, &w, lib.V{N: 1}))
	ch := make(chan lib.Sized, 2)
	ch <- w
	ch <- S{w}
	first, second := <-ch, <-ch
	fmt.Println("12", classify(first), "|", classify(second), "|", first == lib.Sized(w), second == first)
}
