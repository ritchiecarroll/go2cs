// Declaration-only generator: random struct types with embeds of every kind over three packages (lib2, lib that
// imports lib2, main that imports both). Nothing is used: the question is only whether the declarations build.
// Every generated type has a unique token name (lib2: XT000/xt000, lib: YT000/yt000, main: ZT000/zt000), so a build
// error can be mapped to a type by its token. -skip takes tokens to leave out; a type that embeds a left-out type is
// left out too, and no other type changes.
//
//	go run . -seed 1 -n 60 -module dg -out DIR [-skip XT003,zt010]
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

type pkgInfo struct {
	name   string
	upper  string
	lower  string
	deps   []*pkgInfo
	types  []*gtype
	isMain bool
}

type gtype struct {
	pkg      *pkgInfo
	name     string
	exported bool
	kind     string // struct, generic, alias, defined
	iface    bool   // an alias of an interface
	fields0  map[string]bool
	deps     []*gtype
	skipped  bool
	text     string
	note     string
}

type item struct {
	expr   string
	field  string
	iface  bool
	canPtr bool
	dep    *gtype
}

var lean bool

const pool = `
type Namer interface{ Name() string }

type Pair interface {
	First() string
	Second() string
}

type hid interface{ Hid() string }

type Getter[T any] interface{ Get() T }

type NamerAlias = Namer

type pairAlias = Pair

type N struct{ S string }

func (n N) Name() string { return "N:" + n.S }

type P struct{}

func (P) First() string  { return "first" }
func (P) Second() string { return "second" }

type H struct{}

func (H) Hid() string { return "hid" }

type G[T any] struct{ V T }

func (g G[T]) Get() T { return g.V }

type Num int

func (n Num) Name() string { return "Num" }

type E struct{}

func (E) Error() string { return "E" }

var _ hid = H{}
var _ pairAlias = P{}
var _ fmt.Stringer
`

func poolItems(p *pkgInfo, typeParam string) []item {
	var out []item
	add := func(qual string, foreign bool) {
		q := ""
		if qual != "" {
			q = qual + "."
		}
		out = append(out,
			item{expr: q + "Namer", field: "Namer", iface: true},
			item{expr: q + "Pair", field: "Pair", iface: true},
			item{expr: q + "Getter[int]", field: "Getter", iface: true},
			item{expr: q + "Getter[string]", field: "Getter", iface: true},
			item{expr: q + "NamerAlias", field: "NamerAlias", iface: true},
			item{expr: q + "N", field: "N", canPtr: true},
			item{expr: q + "P", field: "P", canPtr: true},
			item{expr: q + "G[int]", field: "G", canPtr: true},
			item{expr: q + "G[string]", field: "G", canPtr: true},
			item{expr: q + "Num", field: "Num", canPtr: true},
			item{expr: q + "E", field: "E", canPtr: true},
		)
		if typeParam != "" {
			out = append(out,
				item{expr: q + "Getter[" + typeParam + "]", field: "Getter", iface: true},
				item{expr: q + "G[" + typeParam + "]", field: "G", canPtr: true},
			)
		}
		if !foreign {
			out = append(out,
				item{expr: "hid", field: "hid", iface: true},
				item{expr: "pairAlias", field: "pairAlias", iface: true},
				item{expr: "H", field: "H", canPtr: true},
			)
		}
	}
	add("", false)
	for _, d := range p.deps {
		add(d.name, true)
	}
	if lean {
		var kept []item
		for _, it := range out {
			if it.field == "Getter" || it.field == "NamerAlias" || it.field == "pairAlias" {
				continue
			}
			kept = append(kept, it)
		}
		out = kept
	}
	out = append(out,
		item{expr: "error", field: "error", iface: true},
		item{expr: "any", field: "any", iface: true},
		item{expr: "fmt.Stringer", field: "Stringer", iface: true},
		item{expr: "int", field: "int"},
		item{expr: "string", field: "string"},
	)
	return out
}

// generated returns the earlier generated types t's package can embed.
func generated(p *pkgInfo, upto int, typeParam string, r *rand.Rand) []item {
	var out []item
	one := func(g *gtype, qual string) {
		q := ""
		if qual != "" {
			if !g.exported {
				return
			}
			q = qual + "."
		}
		switch g.kind {
		case "generic":
			arg := []string{"int", "string"}[r.Intn(2)]
			if typeParam != "" && r.Intn(2) == 0 {
				arg = typeParam
			}
			out = append(out, item{expr: q + g.name + "[" + arg + "]", field: g.name, canPtr: true, dep: g})
		case "alias":
			out = append(out, item{expr: q + g.name, field: g.name, iface: g.iface, canPtr: !g.iface, dep: g})
		default:
			out = append(out, item{expr: q + g.name, field: g.name, canPtr: true, dep: g})
		}
	}
	for _, g := range p.types[:upto] {
		one(g, "")
	}
	for _, d := range p.deps {
		for _, g := range d.types {
			one(g, d.name)
		}
	}
	return out
}

var fieldNames = []string{"Namer", "Pair", "hid", "Name", "First", "x", "V", "Error", "Getter", "Stringer", "N", "error"}
var fieldTypes = []string{"int", "string", "func() string"}
var methodNames = []string{"Name", "First", "Second", "Hid", "Get", "Error", "Namer", "Pair", "String", "Getter"}

func gen(p *pkgInfo, idx int, seed int64) *gtype {
	r := rand.New(rand.NewSource(seed*1000003 + int64(len(p.name))*7919 + int64(idx)*104729))
	g := &gtype{pkg: p, fields0: map[string]bool{}}
	g.exported = p.isMain || r.Intn(10) < 7
	if g.exported {
		g.name = fmt.Sprintf("%sT%03d", p.upper, idx)
	} else {
		g.name = fmt.Sprintf("%st%03d", p.lower, idx)
	}
	roll := r.Intn(100)
	g.kind = "struct"
	typeParam := ""
	switch {
	case roll < 15:
		g.kind, typeParam = "generic", "X"
	case roll < 23:
		g.kind = "alias"
	case roll < 31:
		g.kind = "defined"
	}
	gens := generated(p, idx, typeParam, r)
	pl := poolItems(p, typeParam)

	if g.kind == "alias" {
		var cands []item
		for _, it := range append(gens, pl...) {
			if it.dep != nil && it.dep.kind == "generic" {
				continue
			}
			if it.field == "int" || it.field == "string" || it.field == "any" {
				continue
			}
			cands = append(cands, it)
		}
		it := cands[r.Intn(len(cands))]
		g.iface = it.iface
		if it.dep != nil {
			g.deps = append(g.deps, it.dep)
		}
		g.note = "alias of " + it.expr
		g.text = fmt.Sprintf("type %s = %s\n", g.name, it.expr)
		return g
	}

	if g.kind == "defined" {
		var cands []*gtype
		for _, it := range gens {
			if it.dep != nil && (it.dep.kind == "struct" || it.dep.kind == "defined") {
				cands = append(cands, it.dep)
			}
		}
		if len(cands) == 0 {
			g.kind = "struct"
		} else {
			t := cands[r.Intn(len(cands))]
			expr := t.name
			if t.pkg != p {
				expr = t.pkg.name + "." + t.name
			}
			for f := range t.fields0 {
				g.fields0[f] = true
			}
			g.deps = append(g.deps, t)
			g.note = "defined over " + expr
			g.text = fmt.Sprintf("type %s %s\n", g.name, expr)
			g.text += methods(g, r, "")
			return g
		}
	}

	var lines []string
	n := 1 + r.Intn(3)
	for tries := 0; len(lines) < n && tries < 20; tries++ {
		var it item
		if len(gens) > 0 && r.Intn(2) == 0 {
			it = gens[r.Intn(len(gens))]
		} else {
			it = pl[r.Intn(len(pl))]
		}
		if g.fields0[it.field] {
			continue
		}
		g.fields0[it.field] = true
		expr := it.expr
		if it.canPtr && r.Intn(3) == 0 {
			expr = "*" + expr
		}
		if it.dep != nil {
			g.deps = append(g.deps, it.dep)
		}
		lines = append(lines, "\t"+expr)
	}
	for k := r.Intn(3); k > 0; k-- {
		name := fieldNames[r.Intn(len(fieldNames))]
		if g.fields0[name] {
			continue
		}
		g.fields0[name] = true
		lines = append(lines, "\t"+name+" "+fieldTypes[r.Intn(len(fieldTypes))])
	}
	if typeParam != "" {
		g.fields0["val"] = true
		lines = append(lines, "\tval "+typeParam)
		g.text = fmt.Sprintf("type %s[%s any] struct {\n%s\n}\n", g.name, typeParam, strings.Join(lines, "\n"))
	} else {
		g.text = fmt.Sprintf("type %s struct {\n%s\n}\n", g.name, strings.Join(lines, "\n"))
	}
	g.text += methods(g, r, typeParam)
	return g
}

func methods(g *gtype, r *rand.Rand, typeParam string) string {
	if r.Intn(3) != 0 {
		return ""
	}
	recvType := g.name
	if typeParam != "" {
		recvType += "[" + typeParam + "]"
	}
	out := ""
	used := map[string]bool{}
	for k := 1 + r.Intn(2); k > 0; k-- {
		name := methodNames[r.Intn(len(methodNames))]
		if g.fields0[name] || used[name] {
			continue
		}
		used[name] = true
		recv := "v " + recvType
		if r.Intn(2) == 0 {
			recv = "v *" + recvType
		}
		if name == "Get" {
			out += fmt.Sprintf("\nfunc (%s) Get() int { return 1 }\n", recv)
		} else {
			out += fmt.Sprintf("\nfunc (%s) %s() string { return %q }\n", recv, name, g.name+"."+name)
		}
	}
	return out
}

func main() {
	seed := flag.Int64("seed", 1, "seed")
	n := flag.Int("n", 60, "types per package")
	module := flag.String("module", "dg", "module name")
	out := flag.String("out", "", "output directory")
	flag.BoolVar(&lean, "lean", false, "leave out of the pool what 1.26.11.1 does not build: an instantiated generic interface and an alias of an interface")
	skipArg := flag.String("skip", "", "type tokens to leave out, comma separated")
	flag.Parse()

	lib2 := &pkgInfo{name: "lib2", upper: "X", lower: "x"}
	lib := &pkgInfo{name: "lib", upper: "Y", lower: "y", deps: []*pkgInfo{lib2}}
	mainPkg := &pkgInfo{name: "main", upper: "Z", lower: "z", deps: []*pkgInfo{lib, lib2}, isMain: true}
	pkgs := []*pkgInfo{lib2, lib, mainPkg}

	skip := map[string]bool{}
	for _, s := range strings.Split(*skipArg, ",") {
		if s = strings.TrimSpace(s); s != "" {
			skip[s] = true
		}
	}

	kept, left := 0, 0
	var list strings.Builder
	for _, p := range pkgs {
		for i := 0; i < *n; i++ {
			g := gen(p, i, *seed)
			g.skipped = skip[g.name]
			for _, d := range g.deps {
				if d.skipped {
					g.skipped = true
				}
			}
			p.types = append(p.types, g)
			if g.skipped {
				left++
			} else {
				kept++
			}
			var deps []string
			for _, d := range g.deps {
				deps = append(deps, d.name)
			}
			fmt.Fprintf(&list, "%s %s skipped=%v deps=%s %s\n", g.name, g.kind, g.skipped, strings.Join(deps, ","), g.note)
		}
	}

	for _, p := range pkgs {
		var b strings.Builder
		fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"fmt\"\n", p.name)
		for _, d := range p.deps {
			fmt.Fprintf(&b, "\t\"%s/%s\"\n", *module, d.name)
		}
		b.WriteString(")\n")
		b.WriteString(pool)
		for _, d := range p.deps {
			fmt.Fprintf(&b, "var _ %s.N\n", d.name)
		}
		for _, g := range p.types {
			if !g.skipped {
				b.WriteString("\n" + g.text)
			}
		}
		dir := *out
		file := "main.go"
		if !p.isMain {
			dir = filepath.Join(*out, p.name)
			file = p.name + ".go"
		} else {
			fmt.Fprintf(&b, "\nfunc main() { fmt.Println(\"declared\", %d) }\n", kept)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(dir, file), []byte(b.String()), 0o644); err != nil {
			panic(err)
		}
	}
	if err := os.WriteFile(filepath.Join(*out, "go.mod"), []byte("module "+*module+"\n\ngo 1.26\n"), 0o644); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(*out, "types.txt"), []byte(list.String()), 0o644); err != nil {
		panic(err)
	}
	fmt.Fprintf(os.Stderr, "kept=%d left-out=%d\n", kept, left)
}
