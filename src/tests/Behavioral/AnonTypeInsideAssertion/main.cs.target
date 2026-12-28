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
    var (t, ok) = v._<T>(ᐧ, []);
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
    if (v._<array<ask_type>>(ᐧ, 2) is (var a, true)) {
        fmt.Println(name, "array", a, a[1].N);
    }
    if (v._ᶜʰ<channel<ask_type>>(ᐧ, GoChanDir.Both) is (var c, true)) {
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
    case {} Δx when Δx._<slice<ask_type>>(out var x): {
        return fmt.Sprint("slice ", len(x), x[0].N);
    }
    case {} ᴛ0 when ᴛ0._<map<@string, ask_type>>(out var _):
    case {} ᴛ1 when ᴛ1._<map<ask_typeᴛ1, ask_type>>(out var _): {
        var x = v;
        return fmt.Sprintf("maps %v"u8, x);
    }
    case {} Δx when Δx._<slice<ж<ask_type>>>(out var x): {
        x[0].Value.N++;
        return fmt.Sprint("pointers ", (~x[0]).N);
    }
    case {} Δx when Δx._<slice<ask_typeᴛ4>>(out var x): {
        return "interfaces "u8 + x[0].Name();
    }
    case {} Δx when Δx._<map<@string, ask_typeᴛ4>>(out var x): {
        return "interface map "u8 + x["a"].Name();
    }
    case {} Δx when Δx._ᶠ<Func<ask_type, ask_typeᴛ2>>(out var x): {
        return "func "u8 + x(new ask_type(5)).M;
    }}
    return "other";
}

partial struct args {
    internal nint pkg;
}

internal partial struct tableOne_args /*dyn*/ {
    internal nint a, b;
}

internal partial struct tableOne_tests /*dyn*/ {
    internal @string name;
    internal tableOne_args @in;
}

internal partial struct tableOne_type /*dyn*/ {
    public slice<tableOne_tests> T;
}

internal partial struct tableOne_typeᴛ1 /*dyn*/ {
    internal tableOne_args @in;
}

internal static any tableOne() {
    var tests = slice<tableOne_tests>([new("one", new tableOne_args(1, 2))]);
    var held = (any)new tableOne_type(tests);
    var got = held._<tableOne_type>();
    fmt.Println(got.T[0].name, got.T[0].@in.a + got.T[0].@in.b);
    var (_, ok) = ((any)new map<@string, tableOne_typeᴛ1>{})._<map<@string, tableOne_typeᴛ1>>(ᐧ);
    fmt.Println(ok);
    return tests;
}

internal partial struct tableTwo_args /*dyn*/ {
    internal @string s;
}

internal partial struct tableTwo_tests /*dyn*/ {
    internal @string name;
    internal tableTwo_args @in;
}

internal static void tableTwo(any other) {
    var tests = slice<tableTwo_tests>([new("two", new tableTwo_args("s"))]);
    var (got, ok) = ((any)tests)._<slice<tableTwo_tests>>(ᐧ);
    fmt.Println(got[0].@in.s, ok);
    (_, ok) = other._<slice<tableTwo_tests>>(ᐧ);
    fmt.Println(ok);
}

internal partial struct packageArgs_type /*dyn*/ {
    internal @string name;
    internal args @in;
}

internal static @string packageArgs(any v) {
    var (t, ok) = v._<slice<packageArgs_type>>(ᐧ); if (ok) {
        return fmt.Sprint("package args ", t[0].@in.pkg);
    }
    return "other args";
}

public partial struct declared_type /*dyn*/ {
    public nint Row;
}

public partial interface declared_typeᴛ1 /*dyn*/ {
    @string Label();
}

public partial struct declared_typeᴛ2 /*dyn*/ {
    public nint Deep;
}

public partial struct declared_typeᴛ3 /*dyn*/ {
    public nint Low;
}

public partial struct declared_typeᴛ4 /*dyn*/ {
    public nint Listed;
}

public partial struct declared_typeᴛ5 /*dyn*/ {
    public nint Arg;
}

public partial struct declared_typeᴛ6 /*dyn*/ {
    public nint Result;
}

public partial struct declared_typeᴛ7 /*dyn*/ {
    public nint Method;
}

public partial struct declared_typeᴛ8 /*dyn*/ {
    public nint Var;
}

internal static @string declared(any v) {
    switch (v.type()) {
    case {} Δx when Δx._<slice<declared_type>>(out var x): {
        return fmt.Sprint("generic field ", x[0].Row);
    }
    case {} Δx when Δx._<slice<declared_typeᴛ1>>(out var x): {
        return "generic interface field "u8 + x[0].Label();
    }
    case {} Δx when Δx._<slice<declared_typeᴛ2>>(out var x): {
        return fmt.Sprint("nested field ", x[0].Deep);
    }
    case {} Δx when Δx._<slice<declared_typeᴛ3>>(out var x): {
        return fmt.Sprint("unexported generic's field ", x[0].Low);
    }
    case {} Δx when Δx._<slice<declared_typeᴛ4>>(out var x): {
        return fmt.Sprint("generic slice ", x[0].Listed);
    }
    case {} Δx when Δx._<slice<declared_typeᴛ5>>(out var x): {
        return fmt.Sprint("type argument ", x[0].Arg);
    }
    case {} Δx when Δx._<slice<declared_typeᴛ6>>(out var x): {
        return fmt.Sprint("func result ", x[0].Result);
    }
    case {} Δx when Δx._<slice<declared_typeᴛ7>>(out var x): {
        return fmt.Sprint("method result ", x[0].Method);
    }
    case map<@string, Holder_Plain> x: {
        return fmt.Sprint("plain field ", x["a"].Plain.n);
    }
    case {} Δx when Δx._<slice<declared_typeᴛ8>>(out var x): {
        return fmt.Sprint("func variable ", x[0].Var);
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

    var one = tableOne();
    tableTwo(one);
    fmt.Println(packageArgs(one), packageArgs(makeArgs()));
    foreach (var (_, v) in range(makeDeclared())) {
        fmt.Println(declared(v));
    }
}

} // end main_package
