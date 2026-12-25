import sys
# usage: genla.py <name> <outdir> [excludefile]
name, out = sys.argv[1], sys.argv[2]
excl = set()
if len(sys.argv) > 3:
    excl = set(open(sys.argv[3]).read().split())
types = [("int","sint"),("int8","sint"),("int16","sint"),("int32","sint"),("int64","sint"),
         ("uint","uint"),("uint8","uint"),("uint16","uint"),("uint32","uint"),("uint64","uint"),("uintptr","uint"),
         ("float32","float"),("float64","float"),("complex64","complex"),("complex128","complex"),
         ("MyInt","sint"),("MyI64","sint"),("MyI32","sint"),("MyI8","sint"),("MyU8","uint"),("MyU16","uint"),("MyU64","uint"),
         ("MyF","float"),("MyF32","float"),("MyC","complex")]
decl = """type MyInt int
type MyI64 int64
type MyI32 int32
type MyI8 int8
type MyU8 uint8
type MyU16 uint16
type MyU64 uint64
type MyF float64
type MyF32 float32
type MyC complex128
"""
def shapes(T, k):
    v = "v_" + T
    s = []
    s.append(("lit", "func(b bool) %s { return 7 }" % T))
    s.append(("lit+typed", "func(b bool) %s { if b { return 7 }; return %s }" % (T, v)))
    s.append(("typed+lit", "func(b bool) %s { if b { return %s }; return 7 }" % (T, v)))
    s.append(("expr+typed", "func(b bool) %s { if b { return 1 + 2 }; return %s }" % (T, v)))
    s.append(("rune+typed", "func(b bool) %s { if b { return 'a' }; return %s }" % (T, v)))
    s.append(("shift+typed", "func(b bool) %s { if b { return 1 << 3 }; return %s }" % (T, v)))
    s.append(("lit+shift", "func(b bool) %s { if b { return 7 }; return 1 << 3 }" % T))
    s.append(("lit+rune", "func(b bool) %s { if b { return 7 }; return 'a' }" % T))
    s.append(("named", "func(b bool) (r %s) { if b { return 7 }; r = %s; return }" % (T, v)))
    s.append(("quot+typed", "func(b bool) %s { if b { return 6 / 2.0 }; return %s }" % (T, v)))
    s.append(("nested", "func(b bool) %s { g := func() %s { return 7 }; if b { return g() }; return 2 }" % (T, T)))
    s.append(("flit+typed", "func(b bool) %s { if b { return %s }; return %s }" % (T, "2.5" if k in ("float","complex") else "2.0", v)))
    s.append(("conv+lit", "func(b bool) %s { if b { return %s(4) }; return 7 }" % (T, T)))
    s.append(("arith+lit", "func(b bool) %s { if b { return %s + 1 }; return 7 }" % (T, v)))
    s.append(("switch", "func(b bool) %s { switch { case b: return 1; default: return 2 } }" % T))
    s.append(("loop", "func(b bool) %s { for i := 0; i < 3; i++ { if b { return 5 } }; return %s }" % (T, v)))
    s.append(("iquot+typed", "func(b bool) %s { if b { return 3 / 2 }; return %s }" % (T, v)))
    s.append(("iquot+rem", "func(b bool) %s { if b { return 3 / 2 }; return 7 %% 4 }" % T))
    s.append(("bit+typed", "func(b bool) %s { if b { return 6 | 1 }; return %s }" % (T, v)))
    s.append(("quot+shift", "func(b bool) %s { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }" % T))
    if k in ("sint","float","complex"):
        s.append(("compl+typed", "func(b bool) %s { if b { return ^7 }; return %s }" % (T, v)))
    if k in ("sint","float","complex"):
        s.append(("neg+typed", "func(b bool) %s { if b { return -1 }; return %s }" % (T, v)))
        s.append(("neg", "func(b bool) %s { if b { return -1 }; return +1 }" % T))
    if k == "complex":
        s.append(("imag+typed", "func(b bool) %s { if b { return 2i }; return %s }" % (T, v)))
        s.append(("cplx", "func(b bool) %s { if b { return 1 + 2i }; return 3 }" % T))
    if k in ("sint","uint") and T not in ("int8","MyI8"):
        s.append(("mask+typed", "func(b bool) %s { if b { return 0x7f &^ 3 }; return %s }" % (T, v)))
    return s
L = ["package main", "", 'import "fmt"', "", decl]
for T, k in types:
    L.append("var v_%s %s = 3" % (T, T))
L.append("")
units = []
n = 0
for T, k in types:
    for sh, lit in shapes(T, k):
        n += 1
        u = "u%03d" % n
        if u in excl: continue
        units.append(u)
        L.append("func %s() {" % u)
        L.append("\tf := %s" % lit)
        L.append('\tx := f(true)')
        L.append('\tfmt.Printf("%s %s %s %%v %%v %%v %%T\\n", f != nil, x, f(false), x)' % (u, T, sh))
        L.append("}")
        L.append("")
# other assignment forms, a few types
forms = [("var", "\tvar f = %s"), ("vartyped", "\tvar f func(bool) T = %s"), ("reassign", "\tf := func(b bool) T { return v_T }\n\tf = %s"),
         ("field", "\tvar s struct{ f func(bool) T }\n\ts.f = %s\n\tf := s.f"), ("mapel", "\tm := map[string]func(bool) T{}\n\tm[\"a\"] = %s\n\tf := m[\"a\"]"),
         ("sliceel", "\tfs := make([]func(bool) T, 1)\n\tfs[0] = %s\n\tf := fs[0]"), ("pair", "\tf, g := %s, 5\n\t_ = g"),
         ("anyv", "\tf := %s\n\tvar a any = f\n\tfmt.Printf(\"%%T \", a)")]
for T, k in [("int","sint"),("int64","sint"),("uint8","uint"),("uint16","uint"),("float64","float"),("complex128","complex"),("MyU8","uint"),("MyF","float"),("MyI64","sint")]:
    for fn, form in forms:
        for sh, lit in (shapes(T, k)[:6] + [x for x in shapes(T, k) if x[0] in ('iquot+typed','iquot+rem')]):
            n += 1
            u = "u%03d" % n
            if u in excl: continue
            units.append(u)
            L.append("func %s() {" % u)
            L.append((form.replace(" T", " " + T).replace("v_T", "v_" + T)) % lit)
            L.append('\tx := f(true)')
            L.append('\tfmt.Printf("%s %s %s/%s %%v %%v %%v %%T\\n", f != nil, x, f(false), x)' % (u, T, fn, sh))
            L.append("}")
            L.append("")
L.append("func main() {")
for u in units: L.append("\t%s()" % u)
L.append("}")
import os
os.makedirs(out, exist_ok=True)
open(out + "/main.go", "w").write("\n".join(L) + "\n")
open(out + "/go.mod", "w").write("module %s\n\ngo 1.26\n" % name)
print(n, len(units))
