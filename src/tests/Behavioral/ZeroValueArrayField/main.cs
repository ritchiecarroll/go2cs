namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct holder {
    internal @string name;
    internal array<nint> tbl = new(8);
    internal slice<nint> tail;
}

internal static partial ж<holder> makeHolder(@string name) {
    var h = Ꮡ(new holder(
        name: name,
        tail: new slice<nint>(2)
    ));

    foreach (var i in range(/* h.tbl */ 8)) {
        h.tbl[i] = len(name);
    }

    h.tbl[3] = 42;

    return h;
}

internal static void main() {
    var h = makeHolder("abc");
    nint sum = 0;

    foreach (var (i, v) in range(h.tbl.ΔRangeSnapshot())) {
        sum += i * v;
    }

    fmt.Println(h.name, /* len(h.tbl) */ (nint)8, sum, h.tbl[3], len(h.tail));

    var src = array<nint>([1, 2, 3, 4, 5, 6, 7, 8]);
    var g = new holder(name: "xyz", tbl: src.Clone());
    fmt.Println(g.tbl[0], g.tbl[7], len(g.tbl));
}

} // end main_package
