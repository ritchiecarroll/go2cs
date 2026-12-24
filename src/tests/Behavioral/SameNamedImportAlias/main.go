// Two imported packages of one name, one of them under another name in the file, as a mockgen mock writes it
// (github.com/golang/mock): what a type of the one is in C# does not depend on the other.
package main

import (
	"errors"
	"fmt"

	ersatz "SameNamedImportAlias/ersatz"
	ersatz0 "SameNamedImportAlias/other/ersatz"
)

func one(x any) ersatz.Return { r, _ := x.(ersatz.Return); return r }

func two(x any) ersatz0.Return { r, _ := x.(ersatz0.Return); return r }

func fn(f ersatz.Fn, g ersatz0.Fn) (int, string) { return f(1), g("a") }

func kind(x any) string {
	switch v := x.(type) {
	case ersatz.ID:
		return fmt.Sprint("id1 ", int(v))
	case ersatz0.ID:
		return "id2 " + string(v)
	case ersatz0.Token:
		return fmt.Sprint("tok ", v.T)
	case *ersatz.Err, *ersatz0.Err:
		return fmt.Sprint(v)
	case ersatz.Token:
		return "any"
	}
	return "nil"
}

type nm struct{}

func (nm) Name() string { return "nm" }

func main() {
	fmt.Println(one(1), two(2), ersatz.Of(1), ersatz0.Of(1), ersatz.List{1}, ersatz0.List{"a"})
	fmt.Println(fn(func(i int) int { return i + 1 }, func(s string) string { return s + "b" }))
	fmt.Println([]ersatz.Return{1}, []ersatz0.Return{"x"}, map[ersatz.Any]ersatz0.Any{1: 2})
	fmt.Println(kind(ersatz.ID(1)), kind(ersatz0.ID("s")), kind(ersatz0.Token{T: 3}), kind(&ersatz.Err{Msg: "m"}), kind(&ersatz0.Err{Msg: "m"}), kind(2.5), kind(nil))
	var n ersatz.Num = 3
	var m ersatz0.Num = n
	a, ok := any(nm{}).(ersatz.Named)
	b, ok2 := any(nm{}).(ersatz0.Named)
	fmt.Println(m, a.Name(), ok, b.Name(), ok2)
	var e1 *ersatz.Err
	var err error = fmt.Errorf("w: %w", &ersatz.Err{Msg: "z"})
	fmt.Println(errors.As(err, &e1), e1)
	x, ok := any(1).(ersatz.Any)
	y := any("q").(ersatz0.Any)
	fmt.Println(x, ok, y)
}
