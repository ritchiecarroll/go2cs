# Reads the output of the probe under Go and under one or more converters, and prints the table of the page and the
# grid of each converter: python3 grid.py go.out NAME=converter.out [NAME=converter.out ...]
#
# In a grid a row is a route and a column is a type, in the order of gen.py:
#   .  the name and the equality are Go's            t  equal as in Go, but the name lacks a length or a direction
#   e  the name is Go's, but the type is not equal   x  the name is wrong and the type is not equal
#   P  the route panics                              ?  the arm has no such mark
import sys
from collections import OrderedDict

GROUPS = [
    ("`TypeFor[T]()` written out", ["TypeFor"]),
    ("`TypeOf` of a value, a zero value, `&v`, `(*T)(nil)`", ["TypeOf(value)", "TypeOf(zero value)", "TypeOf(&value).Elem", "TypeOf((*T)(nil)).Elem"]),
    ("`Elem`, `Key` of a slice, array or map type", ["nil slice Elem", "slice Elem", "array Elem", "nil map Elem", "map Elem", "nil map Key", "map Key"]),
    ("`Elem` of a channel type", ["chan Elem", "nil chan<- Elem"]),
    ("`Field(0).Type` of a struct, `Value.Field`", ["struct Field", "named struct Field", "Value.Field", "Value.Field zero", "Value.Interface of zero field"]),
    ("`In`, `Out` of a func or a method", ["func In", "nil func In", "func Out", "method In", "interface method In"]),
    ("`Value.Elem`, `Index`, `MapIndex`", ["ValueOf(&value).Elem", "Value.Index", "Value.MapIndex"]),
    ("`Value.Call`", ["Value.Call", "Value.Call zero, Interface"]),
    ("`New`, `Zero`, `SliceOf`, `PointerTo`", ["New(T).Elem", "New(T).Interface", "Zero(T).Interface", "SliceOf(T).Elem", "SliceOf(T) is []T", "PointerTo(T) is *T"]),
    ("a type of `T` inside `f[T]`, beside the caller's", "generic "),
    ("a type of `T` inside a method of `box[T]`, beside the caller's", "generic type,"),
    ("a type of `T` inside `f[T]`, beside `TypeFor[T]()` there", "inside "),
]


def read(path):
    marks = OrderedDict()
    for line in open(path, errors="replace"):
        f = [x.strip() for x in line.rstrip("\n").split(" | ")]
        if len(f) == 3:
            marks[(f[0], "TypeFor")] = (f[1].replace("TypeFor |", "").strip(), f[2])
        elif len(f) >= 4:
            marks[(f[0], f[1])] = (" | ".join(f[2:-1]), f[-1])
    return marks


def mark(go, key, answer):
    if answer is None:
        return "?"
    if answer[0].startswith("panic"):
        return "P"
    return {(True, True): ".", (False, True): "t", (True, False): "e", (False, False): "x"}[answer[0] == go[key][0], answer[1] == go[key][1]]


def main():
    go = read(sys.argv[1])
    arms = OrderedDict((a.split("=", 1)[0], read(a.split("=", 1)[1])) for a in sys.argv[2:])
    shared = [k for k in go if all(k in d for d in arms.values())]
    routes = list(OrderedDict.fromkeys(r for _, r in go))
    types = list(OrderedDict.fromkeys(t for t, _ in go))
    print(f"{len(go)} marks under Go, {len(shared)} of them in every arm. Each cell: equal as in Go / equal and named as in Go.\n")
    print("| route | marks | " + " | ".join(arms) + " |\n|:--|--:|" + "--:|" * len(arms))
    total = [0] + [[0, 0] for _ in arms]
    for name, rs in GROUPS:
        if isinstance(rs, str):
            rs = [r for r in routes if r.startswith(rs) and not (rs == "generic " and r.startswith("generic type,"))]
        keys = [k for k in shared if k[1] in rs]
        total[0] += len(keys)
        cells = []
        for i, d in enumerate(arms.values(), 1):
            m = [mark(go, k, d.get(k)) for k in keys]
            equal, right = sum(c in ".t" for c in m), m.count(".")
            total[i][0] += equal
            total[i][1] += right
            cells.append(f"{equal:,} / {right:,}")
        print(f"| {name} | {len(keys)} | " + " | ".join(cells) + " |")
    print(f"| **all** | **{total[0]:,}** | " + " | ".join(f"**{e:,} / {r:,}**" for e, r in total[1:]) + " |")
    print("\ntypes, in order: " + " ".join(types))
    for name, d in arms.items():
        print(f"\n{name}")
        for r in routes:
            print(f"{r:30} " + "".join(mark(go, (t, r), d.get((t, r))) if (t, r) in go else " " for t in types).rstrip())


main()
