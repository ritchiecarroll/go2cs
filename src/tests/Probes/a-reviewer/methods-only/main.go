// mgen writes one Go package of random method declarations: receivers of every kind (plain and generic structs, defined
// slices, maps, funcs, arrays and ints; by pointer and by value; with and without a defer), few method names shared by
// many receivers, and arrays, funcs, maps, channels and variadics in the parameters and results. Free functions named like
// the methods take a receiver-like first parameter. main prints the type of a function (which reads the package's
// records for reflect) and calls every method and function once with zero values.
//
// Each type has a unique token, ZT000 and up, so that a compiler error can be traced to its type; -skip leaves the named
// types out, with everything that names them.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

type typ struct {
	name    string
	kind    int // 0 plain struct, 1 generic [V any], 2 generic [K comparable, V any], 3 int, 4 []int, 5 map[string]int, 6 func(int) int, 7 [2]int
	deps    []string
	skipped bool
	decls   []string
	calls   []string
}

var lean, dense, touch bool

var names = []string{"get", "set", "par", "res", "fun", "Each", "Len", "Add"}

func (t *typ) params() string {
	switch t.kind {
	case 1:
		return "[V any]"
	case 2:
		return "[K comparable, V any]"
	}
	return ""
}

func (t *typ) args() string {
	switch t.kind {
	case 1:
		return "[V]"
	case 2:
		return "[K, V]"
	}
	return ""
}

func (t *typ) inst() string {
	switch t.kind {
	case 1:
		return t.name + "[int]"
	case 2:
		return t.name + "[string, int]"
	}
	return t.name
}

func (t *typ) decl() string {
	switch t.kind {
	case 0:
		return "type " + t.name + " struct{ v int }"
	case 1:
		return "type " + t.name + "[V any] struct{ v V }"
	case 2:
		return "type " + t.name + "[K comparable, V any] struct {\n\tk K\n\tv V\n}"
	case 3:
		return "type " + t.name + " int"
	case 4:
		return "type " + t.name + " []int"
	case 5:
		return "type " + t.name + " map[string]int"
	case 6:
		return "type " + t.name + " func(int) int"
	}
	return "type " + t.name + " [2]int"
}

// slot returns a parameter or result type. v is the element type to use where a generic receiver would use V, and inst the
// same type as main writes it. others are the plain types declared so far.
func slot(r *rand.Rand, v string, self string, others []*typ, deps *[]string) string {
	switch r.Intn(22) {
	case 0:
		return "int"
	case 1:
		return "string"
	case 2:
		return "[2]int"
	case 3:
		return "[3]" + v
	case 4:
		return "[2][3]" + v
	case 5:
		return "[]" + v
	case 6:
		return "*[4]" + v
	case 7:
		return "func([2]" + v + ") int"
	case 8:
		return "func(" + v + ") [3]" + v
	case 9:
		return "func() ([2]int, error)"
	case 10:
		return "map[string][2]" + v
	case 11:
		return "chan [5]" + v
	case 12:
		if lean {
			return "[4][2]" + v
		}
		return "struct{ a [2]" + v + " }"
	case 13:
		return "any"
	case 14:
		return "error"
	case 15:
		return "*" + self
	case 16:
		return self
	case 17, 18:
		if len(others) > 0 {
			o := others[r.Intn(len(others))]
			*deps = append(*deps, o.name)
			return []string{"", "*", "[2]", "[]"}[r.Intn(4)] + o.name
		}
		return "[2]string"
	case 19:
		return "[1]" + v
	case 20:
		return "func(...[2]" + v + ")"
	}
	return v
}

func main() {
	seed := flag.Int64("seed", 1, "random seed")
	n := flag.Int("n", 30, "number of types")
	out := flag.String("out", "", "output directory")
	module := flag.String("module", "mg", "module name")
	flag.BoolVar(&lean, "lean", false, "leave out what 1.26.11.1 does not build: an anonymous struct in a signature, a pointer receiver of a func type")
	flag.BoolVar(&dense, "dense", false, "three methods in four take the one shape of their name, so that receivers share C# parameter types")
	flag.BoolVar(&touch, "touch", false, "bodies use their receiver: a field store, a closure, an address, a deferred closure")
	skipArg := flag.String("skip", "", "comma-separated type names to leave out")
	flag.Parse()

	skip := map[string]bool{}
	for _, s := range strings.Split(*skipArg, ",") {
		if s != "" {
			skip[s] = true
		}
	}

	r := rand.New(rand.NewSource(*seed))
	var types []*typ
	var plain []*typ

	for i := 0; i < *n; i++ {
		t := &typ{name: fmt.Sprintf("ZT%03d", i)}
		switch k := r.Intn(12); {
		case k < 3:
			t.kind = 0
		case k < 7:
			t.kind = 1
		case k < 8:
			t.kind = 2
		default:
			t.kind = k - 5
		}

		v, self := "int", t.name
		if t.kind == 1 || t.kind == 2 {
			v, self = "V", t.name+t.args()
		}

		used := map[string]bool{}
		for m, count := 0, 2+r.Intn(4); m < count; m++ {
			name := names[r.Intn(len(names))]
			if used[name] {
				continue
			}
			used[name] = true

			pointer := r.Intn(2) == 0
			if lean && t.kind == 6 {
				pointer = false
			}
			hasDefer := r.Intn(2) == 0
			var ps, callArgs []string
			var rs []string
			templated := dense && r.Intn(4) != 0
			if templated {
				// One shape a name: the C# parameter types agree between receivers, and the lengths differ.
				a, b := fmt.Sprint(1+r.Intn(5)), fmt.Sprint(1+r.Intn(5))
				var pts, rts []string
				switch name {
				case "get":
					pts = []string{"[" + a + "]" + v}
				case "set":
					pts = []string{"[" + a + "]" + v, "int"}
				case "par":
					pts = []string{"func([" + a + "]" + v + ") int"}
				case "res":
					rts = []string{"[" + a + "]" + v}
				case "fun":
					pts, rts = []string{"[" + a + "]int"}, []string{"[" + b + "]" + v}
				case "Each":
					pts = []string{"[]" + v, "[" + a + "]" + v}
				case "Len":
					pts = []string{"*[" + a + "]" + v}
				default:
					pts, rts = []string{"[" + a + "][" + b + "]" + v, "string"}, []string{"[" + a + "]" + v, "error"}
				}
				for p, pt := range pts {
					ps = append(ps, fmt.Sprintf("p%d %s", p, pt))
					callArgs = append(callArgs, "z["+inMain(pt, t)+"]()")
				}
				for q, rt := range rts {
					rs = append(rs, fmt.Sprintf("o%d %s", q, rt))
				}
			}
			for p, pc := 0, r.Intn(4); !templated && p < pc; p++ {
				pt := slot(r, v, self, plain, &t.deps)
				if p == pc-1 && r.Intn(5) == 0 {
					ps = append(ps, fmt.Sprintf("p%d ...%s", p, pt))
					continue
				}
				ps = append(ps, fmt.Sprintf("p%d %s", p, pt))
				callArgs = append(callArgs, "z["+inMain(pt, t)+"]()")
			}
			for q, rc := 0, r.Intn(3); !templated && q < rc; q++ {
				rs = append(rs, fmt.Sprintf("o%d %s", q, slot(r, v, self, plain, &t.deps)))
			}
			recv := "r " + self
			if pointer {
				recv = "r *" + self
			}
			body := "return"
			if hasDefer {
				body = "defer nop(); return"
			}
			if touch {
				// What a body does with its receiver decides how the receiver is passed.
				isStruct := t.kind <= 2
				switch r.Intn(5) {
				case 1:
					if isStruct {
						body = "r.v = r.v; " + body
					} else {
						body = "_ = r; " + body
					}
				case 2:
					body = "f := func() { _ = r }; f(); " + body
				case 3:
					if isStruct {
						body = "q := &r.v; _ = q; " + body
					} else {
						body = "q := &r; _ = q; " + body
					}
				case 4:
					if hasDefer {
						body = "defer func() { _ = r }(); return"
					}
				}
			}
			results := ""
			if len(rs) > 0 {
				results = " (" + strings.Join(rs, ", ") + ")"
			}
			t.decls = append(t.decls, fmt.Sprintf("func (%s) %s(%s)%s { %s }", recv, name, strings.Join(ps, ", "), results, body))
			t.calls = append(t.calls, fmt.Sprintf("\t{\n\t\tvar r %s\n\t\tr.%s(%s)\n\t\tn++\n\t}", t.inst(), name, strings.Join(callArgs, ", ")))
		}

		// A free function with a receiver-like first parameter, named like a method with the type's token behind it.
		if r.Intn(3) == 0 {
			name := names[r.Intn(len(names))]
			first := t.inst()
			if r.Intn(2) == 0 {
				first = "*" + first
			}
			second := slot(r, "int", t.inst(), plain, &t.deps)
			fn := name + "_" + t.name
			t.decls = append(t.decls, fmt.Sprintf("func %s(r %s, p0 %s) (o0 [2]int) { return }", fn, first, second))
			t.calls = append(t.calls, fmt.Sprintf("\t%s(z[%s](), z[%s]())\n\tn++", fn, first, second))
		}

		types = append(types, t)
		if t.kind == 0 || t.kind >= 3 {
			plain = append(plain, t)
		}
	}

	// A skipped type takes with it every type that names it.
	byName := map[string]*typ{}
	for _, t := range types {
		byName[t.name] = t
		if skip[t.name] {
			t.skipped = true
		}
		for _, d := range t.deps {
			if byName[d] != nil && byName[d].skipped {
				t.skipped = true
			}
		}
	}

	var b, list strings.Builder
	b.WriteString("// Code generated by mgen; DO NOT EDIT.\n\npackage main\n\nimport \"fmt\"\n\nfunc nop() {}\n\nfunc z[T any]() (t T) { return }\n\nfunc free(n int) int { return n + 1 }\n\n")
	kept := 0
	for _, t := range types {
		fmt.Fprintf(&list, "%s kind=%d skipped=%v deps=%s\n", t.name, t.kind, t.skipped, strings.Join(t.deps, ","))
		if t.skipped {
			continue
		}
		kept++
		b.WriteString(t.decl() + "\n\n")
		for _, d := range t.decls {
			b.WriteString(d + "\n\n")
		}
	}
	b.WriteString("func main() {\n\tn := 0\n\tfmt.Println(\"declared\", " + fmt.Sprint(kept) + ")\n")
	for _, t := range types {
		if t.skipped {
			continue
		}
		for _, c := range t.calls {
			b.WriteString(c + "\n")
		}
	}
	b.WriteString("\tfmt.Println(\"called\", n)\n\tfmt.Printf(\"%T %v\\n\", free, free(1))\n\tfmt.Println(\"done\")\n}\n")

	if err := os.MkdirAll(*out, 0o755); err != nil {
		panic(err)
	}
	must(os.WriteFile(filepath.Join(*out, "main.go"), []byte(b.String()), 0o644))
	must(os.WriteFile(filepath.Join(*out, "go.mod"), []byte("module "+*module+"\n\ngo 1.26\n"), 0o644))
	must(os.WriteFile(filepath.Join(*out, "types.txt"), []byte(list.String()), 0o644))
	fmt.Fprintf(os.Stderr, "kept=%d left-out=%d\n", kept, len(types)-kept)
}

// inMain writes a slot's type as main names it: the receiver's type parameters stand for int (V) and string (K).
func inMain(slotType string, t *typ) string {
	if t.kind != 1 && t.kind != 2 {
		return slotType
	}
	s := strings.ReplaceAll(slotType, t.name+t.args(), "\x00")
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		isIdent := func(x byte) bool { return x == '_' || x >= '0' && x <= '9' || x >= 'a' && x <= 'z' || x >= 'A' && x <= 'Z' }
		if (c == 'V' || c == 'K') && (i == 0 || !isIdent(s[i-1])) && (i == len(s)-1 || !isIdent(s[i+1])) {
			if c == 'V' {
				out.WriteString("int")
			} else {
				out.WriteString("string")
			}
			continue
		}
		out.WriteByte(c)
	}
	return strings.ReplaceAll(out.String(), "\x00", t.inst())
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
