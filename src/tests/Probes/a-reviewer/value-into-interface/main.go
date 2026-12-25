// value-into-interface: a place X that goes into an interface beside a call that changes X. Every unit reads X into an
// `any` (a variadic argument, an element, a field, a parameter) and calls set(), which changes X and returns 100. The
// output tells whether the value was copied into the interface before or after the call ran: gc copies a struct or an
// array early (it needs the value's address) and reads an int or a string late, so the answers differ by type.
// Usage: go run . > main.go   (then go run the program for the reference, and convert it).
package main

import (
	"fmt"
	"strings"
)

type typ struct {
	name, T, v1 string
	muts        []string // $L is the place
	extra       []string // expressions of this type alone; X is the place, B the call
}

var types = []typ{
	{"struct", "P", "P{1, 2}", []string{"$L = P{9, 2}", "$L.a = 9", "$L.set(9)"}, []string{"fmt.Sprint(X.a, B, X.a)", "fmt.Sprint(X.sum(), B)", "two(X, B) + two(X.a, X)"}},
	{"struct of five", "Big", "Big{1, 2, 3, 4, 5}", []string{"$L = Big{a: 9}", "$L.e = 9"}, []string{"fmt.Sprint(X.e, B, X.e)"}},
	{"struct of one", "One", "One{1}", []string{"$L = One{9}", "$L.a = 9"}, nil},
	{"struct of a pointer", "PP", "PP{&i1}", []string{"$L = PP{&i9}", "$L.p = &i9"}, []string{"fmt.Sprint(*X.p, B, *X.p)"}},
	{"array", "[2]int", "[2]int{1, 2}", []string{"$L = [2]int{9, 2}", "$L[0] = 9"}, []string{"fmt.Sprint(X[0], B, X[0])", "fmt.Sprint(X[:], B)"}},
	{"array of one", "[1]int", "[1]int{1}", []string{"$L = [1]int{9}", "$L[0] = 9"}, nil},
	{"int", "int", "1", []string{"$L = 9", "$L++", "$L += 8"}, []string{"fmt.Sprint(X+0, B, X)", "fmt.Sprint(-X, B)"}},
	{"float", "float64", "1.5", []string{"$L = 9.5"}, nil},
	{"bool", "bool", "false", []string{"$L = true"}, nil},
	{"string", "string", "\"a\"", []string{"$L = \"z\"", "$L += \"!\""}, []string{"fmt.Sprint(X+\"\", B, X)", "fmt.Sprint(len(X), B, X[0])"}},
	{"slice", "[]int", "[]int{1, 2}", []string{"$L = []int{9, 2}", "$L[0] = 9", "$L = append($L, 3)"}, []string{"fmt.Sprint(len(X), B, X[0])"}},
	{"pointer", "*int", "&i1", []string{"$L = &i9", "*$L = 7"}, []string{"fmt.Sprint(*X, B, *X)"}},
	{"map", "map[string]int", "map[string]int{\"a\": 1}", []string{"$L = map[string]int{\"a\": 9}", "$L[\"a\"] = 9"}, nil},
	{"interface", "any", "any(P{1, 2})", []string{"$L = P{9, 2}", "$L = 9"}, nil},
	{"defined int", "K", "K(1)", []string{"$L = 9"}, []string{"fmt.Sprint(X.String(), B, X)"}},
}

type storage struct{ name, setup, place string }

var storages = []storage{
	{"local", "var x $T = $V", "x"},
	{"global", "g$N = $V", "g$N"},
	{"field by pointer", "h := &struct{ x $T }{$V}", "h.x"},
	{"element", "s := []$T{$V, $V}", "s[0]"},
	{"parameter", "", "x"},
}

var exprs = []string{
	"fmt.Sprintln(X, B)", "fmt.Sprint(X, B, X)", "fmt.Sprint(B, X)", "fmt.Sprintf(\"%v %v\", X, B)", "fmt.Sprint([]any{X, B, X})",
	"two(X, B)", "two(any(X), B)", "vars(X, B, X)", "fmt.Sprint(struct {\nv any\nw int\n}{X, B})", "fmt.Sprint(append([]any{}, X, B))",
	"fmt.Sprint([2]any{X, B})", "typed(X, B)", "fmt.Sprint(ident(X), B)", "fmt.Sprint(func() (any, int) { return X, B }())",
	"fmt.Sprint(X, B, X, B, X)", "two(X, two(X, B))", "fmt.Sprint(keep(X), B)",
}

const prelude = `package main

import "fmt"

type P struct{ a, b int }

func (p *P) set(v int) { p.a = v }
func (p P) sum() int    { return p.a + p.b }

type Big struct{ a, b, c, d, e int }
type One struct{ a int }
type PP struct{ p *int }
type K int

func (k K) String() string { return fmt.Sprint("K", int(k)) }

var i1, i9 = 1, 9

func two(a, b any) string        { return fmt.Sprint(a, " ", b) }
func vars(vs ...any) string      { return fmt.Sprint(vs...) }
func typed[T any](a T, b int) string { return fmt.Sprint(a, " ", b) }
func ident[T any](v T) T         { return v }

func chg[T any](p *T, v T) int {
	*p = v
	return 100
}

func (p *P) bump() int {
	p.a = 9
	return 100
}
func keep(v any) any             { return v }
`

func main() {
	var decls, body, calls strings.Builder
	id := 0

	for _, t := range types {
		for mi, mut := range t.muts {
			for _, st := range storages {
				all := append(append([]string{}, exprs...), t.extra...)

				for ei, expr := range all {
					id++
					n := fmt.Sprint(id)
					place := strings.ReplaceAll(st.place, "$N", n)
					setup := strings.NewReplacer("$T", t.T, "$V", t.v1, "$N", n).Replace(st.setup)
					change := strings.ReplaceAll(mut, "$L", place)
					use := strings.NewReplacer("X", place, "B", "set()").Replace(guard(expr))
					use = unguard(use)

					if st.name == "global" {
						fmt.Fprintf(&decls, "var g%s %s\n", n, t.T)
					}

					label := fmt.Sprintf("%s, %s, %s, expr %d", t.name, strings.ReplaceAll(mut, "$L", "X"), st.name, ei+1)

					if st.name == "parameter" {
						fmt.Fprintf(&body, "func u%s(x %s) (out string) {\n\tset := func() int {\n\t\t%s\n\t\treturn 100\n\t}\n\tr := %s\n\treturn fmt.Sprint(r, \"|\", %s)\n}\n\n", n, t.T, change, use, place)
						fmt.Fprintf(&calls, "\tfmt.Printf(\"%%05d %%s | %%s\\n\", %d, %q, clean(u%s(%s)))\n", id, label, n, t.v1)
					} else {
						fmt.Fprintf(&body, "func u%s() (out string) {\n\t%s\n\tset := func() int {\n\t\t%s\n\t\treturn 100\n\t}\n\tr := %s\n\treturn fmt.Sprint(r, \"|\", %s)\n}\n\n", n, setup, change, use, place)
						fmt.Fprintf(&calls, "\tfmt.Printf(\"%%05d %%s | %%s\\n\", %d, %q, clean(u%s()))\n", id, label, n)
					}
				}

				_ = mi
			}
		}
	}

	// Second table (ids after the first): the value is changed without a closure that writes the place by name:
	// through its address handed to a function, through a pointer taken before, and by a pointer method.
	v2 := map[string]string{"struct": "P{9, 2}", "struct of five": "Big{a: 9}", "struct of one": "One{9}", "struct of a pointer": "PP{&i9}",
		"array": "[2]int{9, 2}", "array of one": "[1]int{9}", "int": "9", "float": "9.5", "bool": "true", "string": "\"z\"", "slice": "[]int{9, 2}",
		"pointer": "&i9", "map": "map[string]int{\"a\": 9}", "interface": "any(P{9, 2})", "defined int": "K(9)"}

	for _, t := range types {
		routes := []string{"by address", "by alias"}

		if t.name == "struct" {
			routes = append(routes, "by method")
		}

		for _, route := range routes {
			for _, st := range storages {
				all := append(append([]string{}, exprs...), t.extra...)

				for ei, expr := range all {
					id++
					n := fmt.Sprint(id)
					place := strings.ReplaceAll(st.place, "$N", n)
					setup := strings.NewReplacer("$T", t.T, "$V", t.v1, "$N", n).Replace(st.setup)
					pre, call := "", ""

					switch route {
					case "by address":
						call = "chg(&" + place + ", " + v2[t.name] + ")"
					case "by alias":
						pre = "px := &" + place + "\n\tset := func() int {\n\t\t*px = " + v2[t.name] + "\n\t\treturn 100\n\t}"
						call = "set()"
					case "by method":
						call = place + ".bump()"
					}

					use := unguard(strings.NewReplacer("X", place, "B", call).Replace(guard(expr)))

					if st.name == "global" {
						fmt.Fprintf(&decls, "var g%s %s\n", n, t.T)
					}

					label := fmt.Sprintf("%s, %s, %s, expr %d", t.name, route, st.name, ei+1)

					if st.name == "parameter" {
						fmt.Fprintf(&body, "func u%s(x %s) (out string) {\n\t%s\n\tr := %s\n\treturn fmt.Sprint(r, \"|\", %s)\n}\n\n", n, t.T, pre, use, place)
						fmt.Fprintf(&calls, "\tfmt.Printf(\"%%05d %%s | %%s\\n\", %d, %q, clean(u%s(%s)))\n", id, label, n, t.v1)
					} else {
						fmt.Fprintf(&body, "func u%s() (out string) {\n\t%s\n\t%s\n\tr := %s\n\treturn fmt.Sprint(r, \"|\", %s)\n}\n\n", n, setup, pre, use, place)
						fmt.Fprintf(&calls, "\tfmt.Printf(\"%%05d %%s | %%s\\n\", %d, %q, clean(u%s()))\n", id, label, n)
					}
				}
			}
		}
	}

	fmt.Print(prelude)
	fmt.Print("\n// Addresses differ from run to run: a pointer prints as its target.\nfunc clean(s string) string {\n\tout := []byte{}\n\tfor i := 0; i < len(s); i++ {\n\t\tif s[i] == '0' && i+1 < len(s) && s[i+1] == 'x' {\n\t\t\tout = append(out, \"ptr\"...)\n\t\t\ti += 2\n\t\t\tfor i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] >= 'a' && s[i] <= 'f') {\n\t\t\t\ti++\n\t\t\t}\n\t\t\ti--\n\t\t\tcontinue\n\t\t}\n\t\tif s[i] == '\\n' {\n\t\t\tout = append(out, '~')\n\t\t\tcontinue\n\t\t}\n\t\tout = append(out, s[i])\n\t}\n\treturn string(out)\n}\n\n")
	fmt.Print(decls.String(), "\n", body.String())
	fmt.Print("func main() {\n", calls.String(), "}\n")
}

// The letters X and B inside names must survive the replacement.
var guards = []string{"Big", "\x01", "Sprintln", "\x02", "Sprintf", "\x03", "Sprint", "\x04"}

func guard(s string) string { return strings.NewReplacer(guards...).Replace(s) }

func unguard(s string) string {
	back := make([]string, 0, len(guards))

	for i := 0; i < len(guards); i += 2 {
		back = append(back, guards[i+1], guards[i])
	}

	return strings.NewReplacer(back...).Replace(s)
}
