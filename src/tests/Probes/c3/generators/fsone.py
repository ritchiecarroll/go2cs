#!/usr/bin/env python3
"""fsone.py <from> <to>: one struct type for each program, around one question: an ordinary field named as its STRUCT
type (Q Q, Q *Q), whose struct has FIELDS named as the methods that an embedded interface or struct beside it promotes.

Every value says where it comes from. Lines that Go refuses (each ends with its key, //key) are left out. The programs go
to $OUT/<name>, Go's output to $REF/<name> when REF is set."""
import os, random, re, subprocess, sys, tempfile

first, last = int(sys.argv[1]), int(sys.argv[2])
OUT, REF = os.environ.get("OUT", "out"), os.environ.get("REF")
METHODS = ["Who", "Tag"]
IFACES = {"Namer": ["Who"], "Tagger": ["Tag"], "Both": ["Who", "Tag"]}


def program(seed, name, refused):
    R = random.Random(seed)
    types, n = {}, [0]                        # name -> (package, generic, [(field, kind, type, pointer)], methods)

    def tag():
        n[0] += 1
        return f'"{n[0]}"'

    def spell(t, here):
        p, generic = types[t][:2] if t in types else ("lib", False)
        return ("" if p == here else "lib.") + t + ("[int]" if generic else "")

    def struct(t, package, lower):
        fields, used = [], {t}
        for _ in range(R.choice([1, 2, 2, 3, 3, 4])):
            kind = R.choice(["scalar", "iface", "iface", "ifacefield", "embed", "embed", "named", "named", "named", "other"])
            if kind == "scalar" or kind in ("embed", "named", "other") and not lower:
                f = (R.choice(METHODS + ["Own"]), "scalar", "string", False)
            elif kind == "iface":
                i = R.choice(list(IFACES)); f = (i, "iface", i, False)
            elif kind == "ifacefield":
                i = R.choice(list(IFACES)); f = (i, "ifacefield", i, False)
            else:
                low = R.choice(lower); f = (low if kind != "other" else "R" + low, kind, low, R.random() < .45)
            if f[0] not in used:
                used.add(f[0]); fields.append(f)
        methods = [(m, R.random() < .5) for m in METHODS if m not in used and R.random() < .12]
        types[t] = (package, R.random() < .1, fields, methods)

    for i in range(2):
        fs = [(m, "scalar", "string", False) for m in METHODS + ["Own"] if R.random() < .65]
        types[f"L{i}"] = ("lib", False, fs, [])
    lib = ["L0", "L1"]
    for i in range(2, 4):
        struct(f"L{i}", "lib", lib[:]); lib.append(f"L{i}")
    types["M0"] = ("main", False, [(m, "scalar", "string", False) for m in METHODS if R.random() < .7], [])
    lower = lib + ["M0"]
    for i in range(1, 3):
        struct(f"M{i}", "main", lower[:]); lower.append(f"M{i}")
    top = R.choice(["T", "T", "T", "Namer", "Both", "Tag"])
    struct(top, "main", lower[-4:] + ["M0"])

    def make(t, here, depth=0):
        out = []
        for f, kind, ty, pointer in types[t][2]:
            if kind == "scalar":
                v = f'"{t}.{f} " + {tag()}'
            elif kind in ("iface", "ifacefield"):
                v = R.choice(["lib.Num{S: %s}", "&lib.PNum{S: %s}"]) % tag()
                if R.random() < .05:
                    v = "nil"
            else:
                v = "nil" if pointer and R.random() < .12 else ("&" if pointer else "") + make(ty, here, depth + 1)
            out.append(f"{f}: {v}")
        return spell(t, here) + "{" + ", ".join(out) + "}"

    def declare(t):
        p, generic, fields, methods = types[t]
        lines = [f"type {t}{'[X any]' if generic else ''} struct {{"]
        for f, kind, ty, pointer in fields:
            if kind == "scalar":
                lines.append(f"\t{f} string")
                continue
            s = ("*" if pointer else "") + (("" if p == "lib" else "lib.") + ty if kind in ("iface", "ifacefield") else spell(ty, p))
            lines.append("\t" + (s if kind in ("iface", "embed") else f"{f} {s}"))
        lines.append("}")
        for m, pointer in methods:
            lines.append(f"\nfunc (r {'*' if pointer else ''}{t}{'[X]' if generic else ''}) {m}() string {{ return \"{t}.{m} own\" }}")
        return "\n".join(lines) + "\n"

    library = ["package lib\n"]
    for i, ms in IFACES.items():
        library.append(f"type {i} interface {{\n" + "".join(f"\t{m}() string\n" for m in ms) + "}\n")
    library.append("type Num struct{ S string }\n\nfunc (n Num) Who() string { return \"Num.Who \" + n.S }\nfunc (n Num) Tag() string { return \"Num.Tag \" + n.S }\n")
    library.append("type PNum struct{ S string }\n\nfunc (n *PNum) Who() string { return \"PNum.Who \" + n.S }\nfunc (n *PNum) Tag() string { return \"PNum.Tag \" + n.S }\n")
    library += [declare(t) for t in lib]

    T, body, calls = spell(top, "main"), [], []
    def use(key, code):
        if key not in refused:
            body.append(f"func f{key}() string {{ {code} }} //{key}")
            calls.append(f'\ttry("{key}", f{key}) //{key}')
    for m in METHODS:
        use("call" + m, f"x := mk(); return x.{m}()")
        use("pcall" + m, f"x := mk(); p := &x; return p.{m}()")
        use("value" + m, f"x := mk(); f := x.{m}; return f()")
        use("pvalue" + m, f"x := mk(); p := &x; f := p.{m}; return f()")
        use("expr" + m, f"f := {T}.{m}; return f(mk())")
        use("pexpr" + m, f"x := mk(); f := (*{T}).{m}; return f(&x)")
        use("field" + m, f"x := mk(); return text(x.{m})")
        use("generic" + m, f"return generic{m}(mk())")
        use("pgeneric" + m, f"x := mk(); return generic{m}(&x)")
    for i, ms in IFACES.items():
        say = ' + " " + '.join(f"i.{m}()" for m in ms)
        use("held" + i, f"var i lib.{i} = mk(); return {say}")
        use("pheld" + i, f"x := mk(); var i lib.{i} = &x; return {say}")
        use("asserted" + i, f"var a any = mk(); if i, ok := a.(lib.{i}); ok {{ return {say} }}; return \"no\"")
        use("passerted" + i, f"x := mk(); var a any = &x; if i, ok := a.(lib.{i}); ok {{ return {say} }}; return \"no\"")
    for f, kind, ty, pointer in types[top][2]:
        for m in METHODS:
            use(f"at{f}{m}", f"x := mk(); return text(x.{f}.{m})")
    source = ["package main\n", 'import (\n\t"fmt"\n\n\t"%s/lib"\n)\n' % name]
    source += [declare(t) for t in types if types[t][0] == "main"]
    source += [f"func mk() {T} {{ return {make(top, 'main')} }}\n", "func text(s string) string { return s }\n"]
    source += [f"func generic{m}[N interface{{ {m}() string }}](v N) string {{ return v.{m}() }}\n" for m in METHODS]
    source += ["var _ = lib.Num{}\n", "\n".join(body), '''
func try(key string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(key, "panic:", r)
		}
	}()
	fmt.Println(key, f())
}
''', "func main() {\n" + "\n".join(calls) + "\n}\n"]
    return "\n".join(source), "\n".join(library)


def main():
    made = 0
    for seed in range(first, last + 1):
        name, refused = f"fs{seed}", set()
        folder = os.path.join(OUT, name); os.makedirs(os.path.join(folder, "lib"), exist_ok=True)
        binary = os.path.join(tempfile.gettempdir(), "fsone.bin")
        for _ in range(5):
            text, library = program(seed, name, refused)
            open(os.path.join(folder, "main.go"), "w").write(text)
            open(os.path.join(folder, "lib", "lib.go"), "w").write(library)
            open(os.path.join(folder, "go.mod"), "w").write(f"module {name}\n\ngo 1.23\n")
            built = subprocess.run(["go", "build", "-gcflags=-e", "-o", binary, "."], cwd=folder, capture_output=True, text=True)
            if built.returncode == 0:
                break
            source = text.split("\n")
            more = {k for line in re.findall(r"^\./main\.go:(\d+)", built.stderr, re.M) for k in re.findall(r"//(\w+)$", source[int(line) - 1])}
            if not more - refused:
                break
            refused |= more
        if built.returncode:
            print(name, "Go refuses it:", built.stderr.split("\n")[1][:150]); continue
        made += 1
        if REF:
            ran = subprocess.run([binary], capture_output=True); ref = os.path.join(REF, name); os.makedirs(ref, exist_ok=True)
            for file, data in (("go.out", ran.stdout), ("go.err", ran.stderr), ("go.code", str(ran.returncode).encode()), ("mod", name.encode())):
                open(os.path.join(ref, file), "wb").write(data)
    print(made, "programs")


main()
