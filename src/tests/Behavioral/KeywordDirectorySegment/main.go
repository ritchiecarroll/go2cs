// Keyword directory segment guard: a directory whose name is a keyword in both Go and C# (struct, case, switch,
// interface, default, ...) is legal in a Go import path, though no Go identifier can be spelled that way. The
// namespace segment it becomes must be escaped like any other C# keyword (`@struct`), on the declaring side and in
// every importer. github.com/golang/protobuf/ptypes/struct is the real case: its unescaped namespace was a syntax
// error at every use (36 sites in one module). A directory named like a golib-reserved name (slice, array) is the
// same shape with a rename in place of the escape: the declared segment is Δ-prefixed, and so must every import be.
package main

import (
	"fmt"

	"KeywordDirectorySegment/array/x"
	"KeywordDirectorySegment/case/lib"
	sl "KeywordDirectorySegment/slice"
	structpb "KeywordDirectorySegment/struct"
)

func main() {
	v := structpb.NewValue(2.5)
	fmt.Println(v.Number, v.String())

	var s fmt.Stringer = v
	fmt.Println(s.String())

	p := lib.Pair{First: "go", Second: "cs"}
	fmt.Println(p.Join())

	fmt.Println(sl.Count("a", "b", "c"), x.Twice(21))
}
