// embed-depths: random trees of embedded structs over three packages (main, lib, and lib2 that lib uses),
// one to five levels deep: value and pointer embeds, generic structs, defined types over structs, and a
// few shared field and method names, exported and not, so that depths collide. For every struct, every
// selector that go/types accepts (types.LookupFieldOrMethod, asked from package main) becomes one unit:
// a field by value (read, written, written through its address) and through a pointer to the struct, with
// the whole struct printed after each write; a method by value (called, bound as a value) and through a
// pointer. The by-value and through-a-pointer forms are separate units, so one that does not build does
// not hide the other.
//
// Usage: go run . -seed=1 -n=2 -out=DIR [-module=ed] [-skip=3,17]
// Writes DIR/go.mod, DIR/lib2/lib2.go, DIR/lib/lib.go, DIR/main.go. A label reads
//   00012 main/M7 .Name field string depth 2 of [2 3]
// the depth Go selects, and every depth at which the name is found.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type member struct {
	name string
	kind string // "string" or "int" for a field; "get" or "set" for a method
	ptr  bool
}

type embed struct {
	t   *typ
	ptr bool
	arg string
}

type typ struct {
	pkg, name string
	height    int
	generic   bool
	defOf     *typ
	defArg    string // the type argument when defOf is a generic struct
	embeds    []embed
	fields    []member
	methods   []member
}

var (
	module  = flag.String("module", "ed", "module name")
	seed    = flag.Int64("seed", 1, "seed")
	scale   = flag.Int("n", 1, "scale of the type count")
	out     = flag.String("out", "", "output directory")
	skipArg = flag.String("skip", "", "unit numbers to leave out")
	plantN  = flag.Int("plant", 8, "families of another package's embed beside this package's shallower, equal and deeper field")
	plain   = flag.String("plain", "", "type names that get no methods of their own")
	defsN   = flag.Int("defs", 0, "per package: chains of defined types over defined types, over generic instantiations too")
	rng     *rand.Rand
	all     []*typ
	nextInt = 100
	fset    = token.NewFileSet()
)

var fieldPool = []member{{"Name", "string", false}, {"name", "string", false}, {"ID", "int", false}, {"id", "int", false}, {"Info", "string", false}, {"Kind", "string", false}}
var methodPool = []member{{"Get", "get", false}, {"get", "get", false}, {"Tag", "get", false}, {"Info", "get", false}, {"Kind", "get", false}, {"Set", "set", true}, {"set", "set", true}}
var names = []string{"Name", "name", "ID", "id", "Info", "Kind", "Get", "get", "Tag", "Set", "set"}

func die(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// own is the chance of a field or method of its own: high at the leaves, low above them, so that most
// selectors on a tall struct are promoted ones.
func own(height, leaf, above int) int {
	if height == 0 {
		return leaf
	}
	return above
}

func exported(s string) bool { return s[0] >= 'A' && s[0] <= 'Z' }

func layout(t *typ) *typ {
	for t.defOf != nil {
		t = t.defOf
	}
	return t
}

func canSee(from string, t *typ) bool {
	if t.pkg == from {
		return true
	}
	if !exported(t.name) {
		return false
	}
	return from == "main" || (from == "lib" && t.pkg == "lib2")
}

func ref(t *typ, from, arg string) string {
	s := t.name
	if t.pkg != from {
		s = t.pkg + "." + s
	}
	if t.generic {
		s += "[" + arg + "]"
	}
	return s
}

func fn(prefix string, t *typ, from string) string {
	s := prefix + t.name
	if !exported(t.name) {
		s = strings.ToLower(prefix) + t.name
	}
	if t.pkg != from {
		s = t.pkg + "." + s
	}
	return s
}

func sample(arg string) string {
	if arg == "string" {
		return `"g"`
	}
	return "7"
}

func firstString(t *typ) string {
	for _, f := range layout(t).fields {
		if f.kind == "string" {
			return f.name
		}
	}
	return ""
}

func hasField(t *typ, name string) bool {
	for _, f := range layout(t).fields {
		if f.name == name {
			return true
		}
	}
	return false
}

// depthOf is how far down a name is first found in a type, -1 if nowhere.
func depthOf(t *typ, name string) int {
	for _, f := range layout(t).fields {
		if f.name == name {
			return 0
		}
	}
	for _, m := range t.methods {
		if m.name == name {
			return 0
		}
	}
	best := -1
	for _, e := range layout(t).embeds {
		if d := depthOf(e.t, name); d >= 0 && (best < 0 || d+1 < best) {
			best = d + 1
		}
	}
	return best
}

// plant makes, for a struct of lib or lib2 that promotes an exported field from k levels down, three
// structs of main that embed it beside a chain of main's own holding the same field one level
// shallower than the other package's, at the same depth (ambiguous in Go, so no unit of that name),
// and one level deeper.
func plant(families int) []*typ {
	type cand struct {
		t *typ
		f member
		k int
	}
	var cands []cand
	for _, t := range all {
		if t.pkg == "main" || !exported(t.name) || t.generic {
			continue
		}
		for _, f := range fieldPool {
			if exported(f.name) {
				if k := depthOf(t, f.name); k >= 1 {
					cands = append(cands, cand{t, f, k})
				}
			}
		}
	}
	rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
	if *defsN > 0 {
		sort.SliceStable(cands, func(i, j int) bool { return chainOver(cands[i].t) != nil && chainOver(cands[j].t) == nil })
	}
	var made []*typ
	for i, c := range cands {
		if i >= families {
			break
		}
		for _, own := range []int{c.k, c.k + 1, c.k + 2} {
			cur := &typ{pkg: "main", name: fmt.Sprintf("p%d", len(made)), fields: []member{c.f}}
			made = append(made, cur)
			for d := 1; d < own; d++ {
				w := &typ{pkg: "main", name: fmt.Sprintf("p%d", len(made)), height: d, embeds: []embed{{cur, rng.Intn(100) < 25, "int"}}}
				made = append(made, w)
				cur = w
			}
			top := &typ{pkg: "main", name: fmt.Sprintf("P%d", len(made)), height: 9, embeds: []embed{{c.t, rng.Intn(100) < 25, "int"}, {cur, false, "int"}}}
			if rng.Intn(2) == 0 {
				top.embeds[0], top.embeds[1] = top.embeds[1], top.embeds[0]
			}
			made = append(made, top)
		}
		// A defined type over this one, wrapped once more, beside it: the same field one level further
		// down behind the defined type, in both orders.
		if d := chainOver(c.t); d != nil {
			for _, pair := range [][2]*typ{{c.t, d}, {d, c.t}} {
				w := &typ{pkg: "main", name: fmt.Sprintf("p%d", len(made)), height: 8, embeds: []embed{{pair[1], false, "int"}}}
				made = append(made, w)
				made = append(made, &typ{pkg: "main", name: fmt.Sprintf("P%d", len(made)), height: 9, embeds: []embed{{pair[0], false, "int"}, {w, false, "int"}}})
			}
		}
	}
	return made
}

func makeType(pkg, name string, height int) *typ {
	t := &typ{pkg: pkg, name: name, height: height}
	if height > 0 && rng.Intn(100) < 15 {
		var cands []*typ
		for _, c := range all {
			if c.pkg == pkg && !c.generic && c.height == height {
				cands = append(cands, c)
			}
		}
		if len(cands) > 0 {
			t.defOf = cands[rng.Intn(len(cands))]
		}
	}
	if t.defOf == nil {
		t.generic = rng.Intn(100) < 15
		if height > 0 {
			var below, lower []*typ
			best := -1
			for _, c := range all {
				if canSee(pkg, c) && c.height < height {
					lower = append(lower, c)
					if c.height > best {
						best = c.height
					}
				}
			}
			for _, c := range lower {
				if c.height == best {
					below = append(below, c)
				}
			}
			picked := map[*typ]bool{}
			add := func(c *typ) {
				if picked[c] {
					return
				}
				picked[c] = true
				arg := "int"
				if rng.Intn(2) == 0 {
					arg = "string"
				}
				t.embeds = append(t.embeds, embed{c, rng.Intn(100) < 30, arg})
			}
			if len(below) > 0 {
				add(below[rng.Intn(len(below))])
				t.height = best + 1
				for k := rng.Intn(3); k > 0; k-- {
					add(lower[rng.Intn(len(lower))])
				}
				rng.Shuffle(len(t.embeds), func(i, j int) { t.embeds[i], t.embeds[j] = t.embeds[j], t.embeds[i] })
			} else {
				t.height = 0
			}
		}
		for _, f := range fieldPool {
			if rng.Intn(100) < own(height, 45, 15) {
				t.fields = append(t.fields, f)
			}
		}
		if len(t.embeds) == 0 && len(t.fields) == 0 {
			t.fields = append(t.fields, fieldPool[rng.Intn(len(fieldPool))])
		}
	}
	addMethods(t, height)
	return t
}

func addMethods(t *typ, height int) {
	for _, m := range methodPool {
		if rng.Intn(100) >= own(height, 20, 10) || hasField(t, m.name) {
			continue
		}
		if m.kind == "set" && firstString(t) == "" {
			continue
		}
		if m.kind == "get" {
			m.ptr = rng.Intn(100) < 40
		}
		t.methods = append(t.methods, m)
	}
}

// valArg is the type argument of the generic struct a defined type is over, "" for any other type.
func valArg(t *typ) string {
	for ; t.defOf != nil; t = t.defOf {
		if t.defArg != "" {
			return t.defArg
		}
	}
	return ""
}

// chainOver is a defined type over c, at any number of steps, that main can name; nil if there is none.
func chainOver(c *typ) *typ {
	var best *typ
	for _, d := range all {
		if !canSee("main", d) {
			continue
		}
		for o := d.defOf; o != nil; o = o.defOf {
			if o == c {
				best = d
			}
		}
	}
	return best
}

// chains makes defined types over a struct of the package, each defined two or three times over
// (type D0 S; type D1 D0; type D2 D1), over an instantiation when the struct is generic.
func chains(pkg, upper, lower string, hidden, n int) []*typ {
	var bases, made []*typ
	for _, c := range all {
		if c.pkg == pkg && c.height >= 1 {
			bases = append(bases, c)
		}
	}
	for i := 0; i < n && len(bases) > 0; i++ {
		cur := bases[rng.Intn(len(bases))]
		for k := 2 + rng.Intn(2); k > 0; k-- {
			name := fmt.Sprintf("%sD%d", upper, len(made))
			if rng.Intn(100) < hidden {
				name = fmt.Sprintf("%sd%d", lower, len(made))
			}
			t := &typ{pkg: pkg, name: name, height: cur.height, defOf: cur}
			if cur.generic {
				t.defArg = "int"
				if rng.Intn(2) == 0 {
					t.defArg = "string"
				}
			}
			addMethods(t, cur.height)
			made = append(made, t)
			cur = t
		}
	}
	return made
}

func declText(t *typ) string {
	var b strings.Builder
	if t.defOf != nil {
		fmt.Fprintf(&b, "type %s %s\n\n", t.name, ref(t.defOf, t.pkg, t.defArg))
	} else {
		tp := ""
		if t.generic {
			tp = "[T any]"
		}
		fmt.Fprintf(&b, "type %s%s struct {\n", t.name, tp)
		for _, e := range t.embeds {
			star := ""
			if e.ptr {
				star = "*"
			}
			fmt.Fprintf(&b, "\t%s%s\n", star, ref(e.t, t.pkg, e.arg))
		}
		for _, f := range t.fields {
			fmt.Fprintf(&b, "\t%s %s\n", f.name, f.kind)
		}
		if t.generic {
			b.WriteString("\tVal T\n")
		}
		b.WriteString("}\n\n")
	}
	recv := t.name
	if t.generic {
		recv += "[T]"
	}
	sf := firstString(t)
	for _, m := range t.methods {
		if m.kind == "set" {
			fmt.Fprintf(&b, "func (v *%s) %s(s string) { v.%s = s }\n\n", recv, m.name, sf)
			continue
		}
		tag, star := fmt.Sprintf("%s/%s.%s", t.pkg, t.name, m.name), ""
		if m.ptr {
			tag, star = fmt.Sprintf("(*%s/%s).%s", t.pkg, t.name, m.name), "*"
		}
		body := strconv.Quote(tag)
		if sf != "" {
			body = strconv.Quote(tag+"/") + " + v." + sf
		}
		fmt.Fprintf(&b, "func (v %s%s) %s() string { return %s }\n\n", star, recv, m.name, body)
	}
	return b.String()
}

func helperText(t *typ) string {
	var b strings.Builder
	l := layout(t)
	tp, param, rt := "", "", t.name
	if t.generic {
		tp, param, rt = "[T any]", "val T", t.name+"[T]"
	}
	fmt.Fprintf(&b, "func %s%s(%s) %s {\n", fn("New", t, t.pkg), tp, param, rt)
	var parts []string
	for i, e := range l.embeds {
		call := fn("New", e.t, t.pkg)
		if e.t.generic {
			call += "[" + e.arg + "](" + sample(e.arg) + ")"
		} else {
			call += "()"
		}
		if e.ptr {
			fmt.Fprintf(&b, "\te%d := %s\n", i, call)
			parts = append(parts, fmt.Sprintf("%s: &e%d", e.t.name, i))
		} else {
			parts = append(parts, e.t.name+": "+call)
		}
	}
	for _, f := range l.fields {
		if f.kind == "string" {
			parts = append(parts, f.name+": "+strconv.Quote(t.name+"."+f.name))
		} else {
			nextInt++
			parts = append(parts, fmt.Sprintf("%s: %d", f.name, nextInt))
		}
	}
	if t.generic {
		parts = append(parts, "Val: val")
	} else if a := valArg(t); a != "" {
		parts = append(parts, "Val: "+sample(a))
	}
	fmt.Fprintf(&b, "\treturn %s{%s}\n}\n\n", rt, strings.Join(parts, ", "))

	fmt.Fprintf(&b, "func %s%s(v %s) string {\n\treturn fmt.Sprint(%s", fn("Dump", t, t.pkg), tp, rt, strconv.Quote(t.name+"{"))
	for _, e := range l.embeds {
		arg := "v." + e.t.name
		if e.ptr {
			arg = "*" + arg
		}
		fmt.Fprintf(&b, ", %s(%s), \" \"", fn("Dump", e.t, t.pkg), arg)
	}
	for _, f := range l.fields {
		fmt.Fprintf(&b, ", %s, v.%s, \" \"", strconv.Quote(f.name+"="), f.name)
	}
	if t.generic || valArg(t) != "" {
		b.WriteString(`, "Val=", v.Val`)
	}
	b.WriteString(", \"}\")\n}\n\n")
	return b.String()
}

func header(pkg, body string, withFmt bool) string {
	var imports []string
	if withFmt {
		imports = append(imports, `"fmt"`)
	}
	if pkg != "lib2" && pkg != "lib" && strings.Contains(body, "lib.") {
		imports = append(imports, strconv.Quote(*module+"/lib"))
	}
	if pkg != "lib2" && strings.Contains(body, "lib2.") {
		imports = append(imports, strconv.Quote(*module+"/lib2"))
	}
	s := "package " + pkg + "\n\n"
	if len(imports) > 0 {
		s += "import (\n\t" + strings.Join(imports, "\n\t") + "\n)\n\n"
	}
	return s + body
}

type mapImporter map[string]*types.Package

func (m mapImporter) Import(path string) (*types.Package, error) {
	if p, ok := m[path]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("no package %s", path)
}

func check(path, src string, imp types.Importer) *types.Package {
	f, err := parser.ParseFile(fset, path+".go", src, 0)
	die(err)
	conf := types.Config{Importer: imp}
	pkg, err := conf.Check(path, fset, []*ast.File{f}, nil)
	die(err)
	return pkg
}

func occurrences(T types.Type, pkg *types.Package, name string, depth int, found *[]int) {
	if p, ok := T.(*types.Pointer); ok {
		T = p.Elem()
	}
	if n, ok := T.(*types.Named); ok {
		for i := 0; i < n.NumMethods(); i++ {
			if m := n.Method(i); m.Name() == name && (m.Exported() || m.Pkg() == pkg) {
				*found = append(*found, depth)
			}
		}
	}
	st, ok := T.Underlying().(*types.Struct)
	if !ok {
		return
	}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if f.Name() == name && (f.Exported() || f.Pkg() == pkg) {
			*found = append(*found, depth)
		}
		if f.Embedded() {
			occurrences(f.Type(), pkg, name, depth+1, found)
		}
	}
}

func main() {
	flag.Parse()
	if *out == "" {
		die(fmt.Errorf("-out is required"))
	}
	rng = rand.New(rand.NewSource(*seed))
	skip := map[int]bool{}
	for _, s := range strings.Split(*skipArg, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
			skip[n] = true
		}
	}
	plan := []struct {
		pkg, upper, lower string
		heights           []int
		hidden            int
	}{
		{"lib2", "A", "a", []int{0, 0, 0, 1, 1, 2}, 25},
		{"lib", "B", "b", []int{0, 0, 1, 1, 2, 2, 3, 3}, 25},
		{"main", "M", "m", []int{0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5}, 30},
	}
	decls, helpers := map[string]string{}, map[string]string{}
	noMethods := map[string]bool{}
	for _, s := range strings.Split(*plain, ",") {
		noMethods[strings.TrimSpace(s)] = true
	}
	for _, p := range plan {
		var heights []int
		for i := 0; i < *scale; i++ {
			heights = append(heights, p.heights...)
		}
		sort.Ints(heights)
		for i, h := range heights {
			name := fmt.Sprintf("%s%d", p.upper, i)
			if rng.Intn(100) < p.hidden {
				name = fmt.Sprintf("%s%d", p.lower, i)
			}
			t := makeType(p.pkg, name, h)
			if noMethods[name] {
				t.methods = nil
			}
			all = append(all, t)
			decls[p.pkg] += declText(t)
			helpers[p.pkg] += helperText(t)
		}
		for _, t := range chains(p.pkg, p.upper, p.lower, p.hidden, *defsN) {
			if noMethods[t.name] {
				t.methods = nil
			}
			all = append(all, t)
			decls[p.pkg] += declText(t)
			helpers[p.pkg] += helperText(t)
		}
	}

	for _, t := range plant(*plantN) {
		all = append(all, t)
		decls["main"] += declText(t)
		helpers["main"] += helperText(t)
	}

	type subject struct {
		t   *typ
		arg string
	}
	var subjects []subject
	skeleton := decls["main"]
	for _, t := range all {
		if canSee("main", t) {
			skeleton += fmt.Sprintf("var s%d %s\n", len(subjects), ref(t, "main", "int"))
			subjects = append(subjects, subject{t, "int"})
		}
	}
	imp := mapImporter{}
	imp[*module+"/lib2"] = check(*module+"/lib2", header("lib2", decls["lib2"], false), imp)
	imp[*module+"/lib"] = check(*module+"/lib", header("lib", decls["lib"], false), imp)
	mainPkg := check("main", header("main", skeleton, false), imp)

	var units, calls strings.Builder
	id, rivals := 0, 0
	for i, s := range subjects {
		T := mainPkg.Scope().Lookup(fmt.Sprintf("s%d", i)).Type()
		ctor := fn("New", s.t, "main") + "()"
		if s.t.generic {
			ctor = fn("New", s.t, "main") + "[int](7)"
		}
		dump := fn("Dump", s.t, "main") + "(v)"
		for _, name := range names {
			obj, index, _ := types.LookupFieldOrMethod(T, true, mainPkg, name)
			if obj == nil {
				continue
			}
			var found []int
			occurrences(T, mainPkg, name, 0, &found)
			sort.Ints(found)
			type part struct{ what, body string }
			var parts []part
			switch o := obj.(type) {
			case *types.Var:
				w := []string{`"w1"`, `"w2"`, `"w3"`}
				kind := "string"
				if b, ok := o.Type().(*types.Basic); ok && b.Kind() == types.Int {
					w = []string{"9001", "9002", "9003"}
					kind = "int"
				}
				parts = append(parts, part{"field " + kind + " by value", fmt.Sprintf("\tv := %s\n\tout += fmt.Sprint(\"read=\", v.%s)\n\tv.%s = %s\n\tout += \" write=\" + %s\n\tp := &v.%s\n\t*p = %s\n\tout += \" addr=\" + %s\n",
					ctor, name, name, w[0], dump, name, w[1], dump)})
				parts = append(parts, part{"field " + kind + " through a pointer", fmt.Sprintf("\tv := %s\n\tq := &v\n\tout += fmt.Sprint(\"read=\", q.%s)\n\tq.%s = %s\n\tout += fmt.Sprint(\" ptr=\", q.%s, \" \") + %s\n",
					ctor, name, name, w[2], name, dump)})
			case *types.Func:
				if o.Type().(*types.Signature).Params().Len() == 0 {
					parts = append(parts, part{"method by value", fmt.Sprintf("\tv := %s\n\tout += \"call=\" + v.%s()\n\tf := v.%s\n\tout += \" value=\" + f()\n", ctor, name, name)})
					parts = append(parts, part{"method through a pointer", fmt.Sprintf("\tv := %s\n\tq := &v\n\tout += \"ptr=\" + q.%s()\n", ctor, name)})
				} else {
					parts = append(parts, part{"setter by value", fmt.Sprintf("\tv := %s\n\tv.%s(\"s1\")\n\tout += \"call=\" + %s\n", ctor, name, dump)})
					parts = append(parts, part{"setter as a value", fmt.Sprintf("\tv := %s\n\tf := v.%s\n\tf(\"s3\")\n\tout += \"value=\" + %s\n", ctor, name, dump)})
					parts = append(parts, part{"setter through a pointer", fmt.Sprintf("\tv := %s\n\tq := &v\n\tq.%s(\"s2\")\n\tout += \"ptr=\" + %s\n", ctor, name, dump)})
				}
			}
			for _, p := range parts {
				id++
				if len(found) > 1 {
					rivals++
				}
				if skip[id] {
					continue
				}
				label := fmt.Sprintf("%s/%s .%s %s depth %d of %v", s.t.pkg, s.t.name, name, p.what, len(index)-1, found)
				fmt.Fprintf(&units, "func u%05d() (out string) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tout += fmt.Sprint(\" PANIC: \", r)\n\t\t}\n\t}()\n%s\treturn\n}\n\n", id, p.body)
				fmt.Fprintf(&calls, "\tfmt.Printf(\"%%05d %%s | %%s\\n\", %d, %q, u%05d())\n", id, label, id)
			}
		}
	}
	mainBody := decls["main"] + helpers["main"] + units.String() + "func main() {\n" + calls.String() + "}\n"
	files := map[string]string{
		"go.mod":       "module " + *module + "\n\ngo 1.26\n",
		"lib2/lib2.go": header("lib2", decls["lib2"]+helpers["lib2"], true),
		"lib/lib.go":   header("lib", decls["lib"]+helpers["lib"], true),
		"main.go":      header("main", mainBody, true),
	}
	for name, text := range files {
		path := filepath.Join(*out, filepath.FromSlash(name))
		die(os.MkdirAll(filepath.Dir(path), 0o755))
		die(os.WriteFile(path, []byte(text), 0o644))
	}
	fmt.Fprintf(os.Stderr, "types=%d subjects=%d units=%d with-rivals=%d skipped=%d\n", len(all), len(subjects), id, rivals, len(skip))
}
