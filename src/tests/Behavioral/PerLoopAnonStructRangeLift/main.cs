namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct named {
    internal nint n;
    internal @string s;
}

internal partial struct main_type /*dyn*/ {
    internal any collection;
    internal @string msg;
}

internal partial struct main_ps /*dyn*/ {
    internal nint a;
    internal @string m;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    internal float64 v;
}

internal static partial void main() {
    slice<Func<@string>> fs = default;
    {
        ref var c = ref heap(new main_type(), out var Ꮡc);
        foreach (var (_, vᴛ1) in range(slice<main_type>([
            new(collection: slice<nint>([2, 1]), msg: "ints"),
            new(collection: new EmptyStruct(), msg: "empty")
        ]))) {
            c = vᴛ1;

            fs = append(fs, [GoFunc("main.func1")] () => fmt.Sprintf("%v %s"u8, Ꮡc.Value.collection, Ꮡc.Value.msg));
        }
    }
    foreach (var (_, f) in range(fs)) {
        fmt.Println("captured:", f());
    }

    slice<ж<main_ps>> ps = default;
    {
        ref var c = ref heap(new main_ps(), out var Ꮡc);
        foreach (var (_, vᴛ2) in range(slice<main_ps>([new(1, "x"), new(2, "y")]))) {
            c = vᴛ2;

            ps = append(ps, Ꮡc);
        }
    }
    fmt.Println("pointers:", (~ps[0]).a, (~ps[0]).m, (~ps[1]).a, (~ps[1]).m, ps[0] == ps[1]);

    slice<ж<nint>> ks = default;
    {
        ref var i = ref heap(new nint(), out var Ꮡi);
        main_typeᴛ1 c = default;
        foreach (var (iᴛ1, vᴛ3) in range(array<main_typeᴛ1>([new(1.5D), new(2.5D)]))) {
            i = iᴛ1;
            c = vᴛ3;

            ks = append(ks, Ꮡi);
            fmt.Println("array:", i, c.v);
        }
    }
    fmt.Println("keys:", ks[0].Value, ks[1].Value, ks[0] == ks[1]);

    slice<ж<named>> ns = default;
    {
        ref var c = ref heap(new named(), out var Ꮡc);
        foreach (var (_, vᴛ4) in range(slice<named>([new(3, "z"), new(4, "w")]))) {
            c = vᴛ4;

            ns = append(ns, Ꮡc);
        }
    }
    fmt.Println("named:", ns[0].n, ns[0].s, ns[0] == ns[1]);
}

} // end main_package
