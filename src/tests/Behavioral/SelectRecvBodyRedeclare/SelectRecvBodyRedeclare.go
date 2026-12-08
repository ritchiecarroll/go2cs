// A select receive's `case e, ok := <-c:` declares `ok` in the clause's implicit block, and a
// `t, ok := m[e]` in that clause's body is in the SAME block, so Go reads it as declaring `t`
// and REUSING `ok`. go/types records that `ok` as a use, not a definition.
//
// The variable-analysis pass declares the comm clause's bindings in the select's scope and
// gives the clause body a scope of its own, so the body's `ok` was neither found in the current
// scope nor defined by go/types: it was left unmarked and emitted as a second declaration,
// `var (t, ok) = m[e, ꟷ];` -- CS0136 against the case label's `out var ok`, then CS0841. The
// reuse is now read from go/types, emitting `(var t, ok) = m[e, ꟷ];`.
//
// Guards fsnotify's cmd/fsnotify dedup.go. The type-switch arm is a control: its clause
// binding `x` is reused by `x, err :=` in the body and already converted correctly.
package main

import (
	"errors"
	"fmt"
)

func lookup(m map[string]int, k string) (int, error) {
	if v, ok := m[k]; ok {
		return v, nil
	}
	return 0, errors.New("missing " + k)
}

func main() {
	m := map[string]int{"x": 7}
	var errs chan error // nil: never ready
	names := make(chan string, 2)
	names <- "x"
	names <- "y"

	for i := 0; i < 2; i++ {
		select {
		case err, ok := <-errs:
			fmt.Println("err", err, ok)
		case e, ok := <-names:
			// `ok` is the case clause's own: this := declares t and REUSES ok.
			t, ok := m[e]
			fmt.Println("name", e, t, ok)
		}
	}

	var v any = 3
	switch x := v.(type) {
	case int:
		x, err := lookup(m, "y")
		fmt.Println("int", x, err)
	}
}
