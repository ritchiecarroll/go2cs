"""The programs of the constraint table: a generic function hands its type parameter on to another one.

Each program is one choice for each factor below. The whole product is too large to build, so the table is a covering set: every
combination of values of any three factors is in at least one program. The set is the same on every run.
"""
import itertools

FACTORS = {
    # The constraint of the function that is called, and of the one that this calls in turn. 'embeds' embeds the inner one.
    "outer": ["own", "foreign", "foreign-embed", "alias", "foreign-alias", "error", "inline", "embeds", "alias-embeds"],
    "inner": ["own", "foreign", "foreign-embed", "alias", "foreign-alias", "error", "inline"],
    # The element type. An embed takes its methods from package dep, or from the package that holds the functions.
    "element": ["plain", "generic", "alias", "foreign-generic", "embed-dep", "generic-embed-dep", "embed-home", "generic-embed-home"],
    "kind": ["value", "pointer"],
    # Where the functions are: beside main, or in a library, whose inner function is exported or not.
    "place": ["main", "library", "library-exported"],
    "way": ["slice", "spread", "element", "method", "func-value", "two-steps", "mutual", "direct"],
    # Whether the caller's code replaces an element while the function runs.
    "write": ["none", "during"],
}


def covering(strength=3):
    """The choices, each a tuple in the order of FACTORS: greedy, and without chance."""
    names = list(FACTORS)
    columns = list(itertools.combinations(range(len(names)), strength))
    left = {(c, v) for c in columns for v in itertools.product(*(FACTORS[names[i]] for i in c))}
    order = sorted(left, key=lambda item: (item[0], [FACTORS[names[i]].index(v) for i, v in zip(*item)]))
    chosen = []

    for seed in order:
        if seed not in left:
            continue

        row = dict(zip(*seed))

        for i in sorted(set(range(len(names))) - set(row), key=lambda i: -len(FACTORS[names[i]])):
            def gain(value):
                trial = {**row, i: value}
                return sum((c, tuple(trial[j] for j in c)) in left for c in columns if i in c and all(j in trial for j in c))

            row[i] = max(FACTORS[names[i]], key=lambda value: (gain(value), -((FACTORS[names[i]].index(value) - len(chosen)) % len(FACTORS[names[i]]))))

        for c in columns:
            left.discard((c, tuple(row[i] for i in c)))

        chosen.append(tuple(row[i] for i in range(len(names))))

    return chosen


def name_of(choice):
    return "t_" + "_".join(value.replace("-", "") for value in choice)


BASES = """
type BaseV struct{ N int }

func (b BaseV) M() string     { return fmt.Sprint("%(p)s", b.N) }
func (b BaseV) Error() string { return fmt.Sprint("%(p)se", b.N) }
func (b BaseV) ID() int       { return b.N }

type BaseP struct{ N int }

func (b *BaseP) M() string     { return fmt.Sprint("%(p)s", b.N) }
func (b *BaseP) Error() string { return fmt.Sprint("%(p)se", b.N) }
func (b *BaseP) ID() int       { return b.N }
"""

DEP = """package dep

import "fmt"

type M interface{ M() string }
type E interface{ Error() string }
type AliasM = interface{ M() string }
type AliasE = interface{ Error() string }
type WideM interface {
	M() string
	ID() int
}
type WideE interface {
	Error() string
	ID() int
}
type AliasWideM = interface {
	M() string
	ID() int
}
type AliasWideE = interface {
	Error() string
	ID() int
}
""" + BASES % {"p": "d"} + """
type GenV[T any] struct{ V T }

func (g GenV[T]) M() string     { return fmt.Sprint("g", g.V) }
func (g GenV[T]) Error() string { return fmt.Sprint("ge", g.V) }
func (g GenV[T]) ID() int       { return len(fmt.Sprint(g.V)) }

type GenP[T any] struct{ V T }

func (g *GenP[T]) M() string     { return fmt.Sprint("g", g.V) }
func (g *GenP[T]) Error() string { return fmt.Sprint("ge", g.V) }
func (g *GenP[T]) ID() int       { return len(fmt.Sprint(g.V)) }
"""


def program(choice):
    """The files of one program, by path."""
    c = dict(zip(FACTORS, choice))
    name = name_of(choice)
    err = "error" in (c["outer"], c["inner"])
    method, short = ("Error", "E") if err else ("M", "M")
    library = c["place"] != "main"

    inner = {"own": "In", "foreign": "dep." + short, "foreign-embed": "In", "alias": "In", "foreign-alias": "dep.Alias" + short,
             "error": "error", "inline": "interface{ any; %s() string }" % method}[c["inner"]]
    inner_decl = {"own": "type In interface{ %s() string }\n" % method, "foreign-embed": "type In interface{ dep.%s }\n" % short,
                  "alias": "type In = interface{ %s() string }\n" % method}.get(c["inner"], "")
    wide = "interface {\n\t%s() string\n\tID() int\n}\n" % method
    embeds = "interface {\n\t%s\n\tID() int\n}\n" % (inner if c["inner"] != "inline" else "interface{ %s() string }" % method)
    outer = {"foreign": "dep.Wide" + short, "foreign-alias": "dep.AliasWide" + short, "error": "error",
             "inline": "interface{ any; %s() string; ID() int }" % method}.get(c["outer"], "Out")
    outer_decl = {"own": "type Out " + wide, "alias": "type Out = " + wide, "embeds": "type Out " + embeds, "alias-embeds": "type Out = " + embeds,
                  "foreign-embed": "type Out interface {\n\tdep.%s\n\tID() int\n}\n" % short}.get(c["outer"], "")

    fn = "Join" if c["place"] == "library-exported" else "join"
    ident = "len(xs)" if c["outer"] == "error" else "xs[0].ID()"
    join = "func %s[S %s](xs []S) (r string) {\n\tfor _, x := range xs {\n\t\tr += x.%s() + \" \"\n\t}\n\treturn\n}\n" % (fn, inner, method)
    head = "func List[E %s](xs []E, f func()) string {\n\tfirst := fmt.Sprint(%s, \" \")\n\tf()\n\treturn first + " % (outer, ident)
    body = {
        "slice": join + head + "%s(xs)\n}\n" % fn,
        "spread": join.replace("xs []S", "xs ...S") + head + "%s(xs...) + %s(xs[1], xs[0])\n}\n" % (fn, fn),
        "element": "func %s[S %s](x S) string { return x.%s() }\n" % (fn, inner, method) + head + "%s(xs[0]) + %s(xs[1])\n}\n" % (fn, fn),
        "method": join + "type Store[E %s] struct{ xs []E }\n\nfunc (s *Store[E]) Text() string { return %s(s.xs) }\n" % (outer, fn) + head + "(&Store[E]{xs}).Text()\n}\n",
        "func-value": join + head + "func() string { g := %s[E]; return g(xs) }()\n}\n" % fn,
        "two-steps": join + "func mid[E %s](xs []E) string { return %s(xs) }\n" % (outer, fn) + head + "mid(xs)\n}\n",
        "mutual": join + "func a[S %s](xs []S, n int) string {\n\tif n == 0 {\n\t\treturn %s(xs)\n\t}\n\treturn b(xs, n-1)\n}\nfunc b[S %s](xs []S, n int) string { return a(xs, n) + xs[1].%s() }\n"
                  % (inner, fn, inner, method) + head + "a(xs, 2)\n}\n",
        # The inner function alone, called with the element type itself.
        "direct": "func List[E %s](xs []E, f func()) (r string) {\n\tf()\n\tfor _, x := range xs {\n\t\tr += x.%s() + \" \"\n\t}\n\treturn\n}\n" % (inner, method),
    }[c["way"]]
    if c["way"] == "direct":
        outer_decl = ""

    receiver, p = ("*", "P") if c["kind"] == "pointer" else ("", "V")
    home = "lib." if library else ""
    methods = "\nfunc (e %%s) M() string     { return fmt.Sprint(\"%s\", e.n) }\nfunc (e %%s) Error() string { return fmt.Sprint(\"%se\", e.n) }\nfunc (e %%s) ID() int       { return e.n }\n"
    base = {"embed-dep": "dep.Base", "generic-embed-dep": "dep.Base", "embed-home": home + "Base", "generic-embed-home": home + "Base"}.get(c["element"], "") + p
    element, typ, make = {
        "plain": ("type el struct{ n int }\n" + methods % ("p", "p") % ((receiver + "el",) * 3), "el", "el{%d}"),
        "generic": ("type el[T any] struct {\n\tn int\n\tv T\n}\n" + methods % ("t", "t") % ((receiver + "el[T]",) * 3), "el[string]", "el[string]{n: %d}"),
        "alias": ("type el = dep.Base%s\n" % p, "el", "el{N: %d}"),
        "foreign-generic": ("type el = dep.Gen%s[int]\n" % p, "el", "el{V: %d}"),
        "embed-dep": ("type el struct{ %s }\n" % base, "el", "el{%s{N: %%d}}" % base),
        "generic-embed-dep": ("type el[T any] struct {\n\t%s\n\tv T\n}\n" % base, "el[string]", "el[string]{Base%s: %s{N: %%d}}" % (p, base)),
        "embed-home": ("type el struct{ %s }\n" % base, "el", "el{%s{N: %%d}}" % base),
        "generic-embed-home": ("type el[T any] struct {\n\t%s\n\tv T\n}\n" % base, "el[string]", "el[string]{Base%s: %s{N: %%d}}" % (p, base)),
    }[c["element"]]
    make = ("&" if receiver else "") + make
    write = "xs[0] = " + make % 7 if c["write"] == "during" else ""

    functions = inner_decl + outer_decl + body
    needs_base = c["element"].endswith("embed-home")
    declared = functions + (BASES % {"p": "h"} if needs_base else "")
    main = element + "\nfunc main() {\n\txs := []%s%s{%s, %s}\n\tfmt.Println(%sList(xs, func() { %s }), xs[0].%s())\n" % (
        receiver, typ, make % 1, make % 2, home, write, method)
    if c["place"] == "library-exported" and c["way"] != "direct":
        main += "\tfmt.Println(lib.Join(%s))\n" % {"spread": "xs...", "element": "xs[1]"}.get(c["way"], "xs")
    main += "}\n"

    def source(package, text):
        imports = ['"fmt"'] if "fmt." in text else []
        imports += ['"%s/dep"' % name] if "dep." in text else []
        imports += ['"%s/lib"' % name] if "lib." in text else []
        return "package %s\n\nimport (\n%s)\n\n%s" % (package, "".join("\t%s\n" % i for i in imports), text)

    files = {"go.mod": "module %s\n\ngo 1.24\n" % name, "dep/dep.go": DEP}
    if library:
        files["lib/lib.go"] = source("lib", declared).replace("import (\n)\n\n", "")
        files["main.go"] = source("main", main)
    else:
        files["main.go"] = source("main", declared + "\n" + main)
    return files
