namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct box<T> {
    internal T v;
}

internal static T id<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static (T, bool) get<T>(any v) {
    var (t, ok) = v._<T>(ᐧ);
    return (t.ΔCopy(), ok);
}

public partial struct ask_type /*dyn*/ {
    public nint N;
}

internal partial struct ask_typeᴛ1 /*dyn*/ {
    public @string K;
}

internal partial struct ask_typeᴛ2 /*dyn*/ {
    public @string M;
}

internal partial struct ask_typeᴛ3_L /*dyn*/ {
    public nint Q;
}

internal partial struct ask_typeᴛ3 /*dyn*/ {
    public slice<ask_typeᴛ3_L> L;
}

public partial interface ask_typeᴛ4 /*dyn*/ {
    @string Name();
}

internal partial struct ask_typeᴛ5 /*dyn*/ {
    public nint N; /*`json:"n"`*/
}

internal partial struct ask_typeᴛ6 /*dyn*/ {
    public int64 N;
}

internal static partial void ask(@string name, any v) {
    if (v._<slice<ask_type>>(out var s)) {
        fmt.Println(name, "slice", s, len(s), s[0].N);
    }
    {
        var (m, ok) = v._<map<@string, ask_type>>(ᐧ); if (ok) {
            fmt.Println(name, "map", m, m["a"].N);
        }
    }
    {
        var (m, ok) = v._<map<ask_typeᴛ1, ask_type>>(ᐧ); if (ok) {
            fmt.Println(name, "key and value", m, m[new ask_typeᴛ1("a")].N);
        }
    }
    {
        var (p, ok) = v._<slice<ж<ask_type>>>(ᐧ); if (ok) {
            fmt.Println(name, "slice of pointers", (~p[0]).N);
        }
    }
    {
        var (p, ok) = v._<ж<slice<ask_type>>>(ᐧ); if (ok) {
            fmt.Println(name, "pointer to slice", (p.ValueSlot)[0].N);
        }
    }
    if (v._<array<ask_type>>(out var a)) {
        fmt.Println(name, "array", a, a[1].N);
    }
    if (v._<channel<ask_type>>(out var c)) {
        fmt.Println(name, "chan", (ᐸꟷ(c)).N);
    }
    if (v._ᶠ<Func<ask_type, ask_typeᴛ2>>(out var f)) {
        fmt.Println(name, "func", f(new ask_type(4)).M);
    }
    if (v._<box<slice<ask_type>>>(out var b)) {
        fmt.Println(name, "type argument", b.v);
    }
    if (v._<map<@string, slice<ask_typeᴛ3>>>(out var d)) {
        fmt.Println(name, "nested", d, d["a"][0].L[0].Q);
    }
    if (v._<slice<ask_typeᴛ4>>(out var i)) {
        fmt.Println(name, "interfaces", i[0].Name());
    }
    {
        var (t, ok) = v._<slice<ask_typeᴛ5>>(ᐧ); if (ok) {
            fmt.Println(name, "tagged", t);
        }
    }
    {
        var (t, ok) = v._<slice<ask_typeᴛ6>>(ᐧ); if (ok) {
            fmt.Println(name, "int64", t);
        }
    }
}

internal static @string classify(any v) {
    switch (v.type()) {
    case null: {
        return "nil";
    }
    case slice<ask_type> x: {
        return fmt.Sprint("slice ", len(x), x[0].N);
    }
    case map<@string, ask_type> _:
    case map<ask_typeᴛ1, ask_type> _: {
        var x = v;
        return fmt.Sprintf("maps %v"u8, x);
    }
    case slice<ж<ask_type>> x: {
        x[0].Value.N++;
        return fmt.Sprint("pointers ", (~x[0]).N);
    }
    case slice<ask_typeᴛ4> x: {
        return "interfaces "u8 + x[0].Name();
    }
    case map<@string, ask_typeᴛ4> x: {
        return "interface map "u8 + x["a"].Name();
    }
    case {} Δx when Δx._ᶠ<Func<ask_type, ask_typeᴛ2>>(out var x): {
        return "func "u8 + x(new ask_type(5)).M;
    }}
    return "other";
}

internal partial struct main_type /*dyn*/ {
    internal @string name;
    internal any v;
}

public partial struct main_typeᴛ1_Cases /*dyn*/ {
    public nint In, Out;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public @string Name;
    public slice<main_typeᴛ1_Cases> Cases;
}

internal partial struct main_typeᴛ2_Next /*dyn*/ {
    public nint P;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    public nint N;
    public ж<main_typeᴛ2_Next> Next;
}

internal partial struct main_a /*dyn*/ {
    public nint M;
}

internal static void main() {
    var evalᴛ1 = makeSlice();
    var evalᴛ2 = MakeSlice();
    var evalᴛ3 = makeTyped();
    var evalᴛ4 = MakeTyped();
    var evalᴛ5 = new maker().rows();
    var evalᴛ6 = makeAppended();
    var evalᴛ7 = func([GoFunc("main.func1")] any () => {
        return slice<ask_type>([new(77)]);
    })();
    var evalᴛ8 = makeMap();
    var evalᴛ9 = makeBoth();
    var evalᴛ10 = makePointers();
    var evalᴛ11 = makePointer();
    var evalᴛ12 = makeArray();
    var evalᴛ13 = makeChan();
    var evalᴛ14 = makeFunc();
    var evalᴛ15 = makeBox();
    var evalᴛ16 = makeNested();
    var evalᴛ17 = makeInterfaces();
    var evalᴛ18 = makeInterfaceMap();
    var evalᴛ19 = makeTagged();
    var evalᴛ20 = makeInt64();
    var evalᴛ21 = makeNamed();
    foreach (var (_, x) in range(slice<main_type>([
        new("local", evalᴛ1), new("exported", evalᴛ2), new("typed", evalᴛ3), new("exported typed", evalᴛ4),
        new("var", rows), new("exported var", Rows), new("method", evalᴛ5), new("appended", evalᴛ6),
        new("closure", evalᴛ7),
        new("map", evalᴛ8), new("both", evalᴛ9), new("pointers", evalᴛ10), new("pointer", evalᴛ11),
        new("array", evalᴛ12), new("chan", evalᴛ13), new("func", evalᴛ14), new("box", evalᴛ15), new("nested", evalᴛ16),
        new("interfaces", evalᴛ17), new("interface map", evalᴛ18),
        new("tagged", evalᴛ19), new("int64", evalᴛ20), new("named", evalᴛ21), new("nil", default)
    ]))) {
        ask(x.name, x.v);
        fmt.Println(x.name, "is", classify(x.v));
    }

    var (a, ok) = get<slice<ask_type>>(makeSlice());
    fmt.Println(a, ok);
    (var b, ok) = get<map<@string, ask_typeᴛ4>>(makeInterfaceMap());
    fmt.Println(b["a"].Name(), ok);
    (var c, ok) = get<map<ask_typeᴛ1, ask_type>>(makeBoth());
    fmt.Println(c, ok);
    var name = id<slice<ask_typeᴛ4>>;
    fmt.Println(name(makeInterfaces()._<slice<ask_typeᴛ4>>())[0].Name());
    var lit = new box<slice<ask_typeᴛ4>>([((label)(@string)"z")]);
    box<map<@string, ask_typeᴛ4>> zero = default;
    fmt.Println(lit.v[0].Name(), zero.v == nil);

    (var cases, ok) = makeTable()._<main_typeᴛ1>(ᐧ);
    fmt.Println(cases, ok, cases.Cases[1].Out);
    (var node, ok) = makeNode()._<main_typeᴛ2>(ᐧ);
    fmt.Println(node.N, (~node.Next).P, ok);
    (var both, ok) = ((any)MakeTable())._<main_typeᴛ1>(ᐧ);
    fmt.Println(both, ok, Table.Cases[0].In);

    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func2.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        fmt.Println(makeSlice()._<slice<main_a>>());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var s = rows;
    var t = ((any)s)._<slice<ask_type>>();
    t[0].N = 100;
    t = append(t, new ask_type(8));
    fmt.Println(rows, t);
}

} // end main_package
