namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial struct celsius /*num:float64*/;

partial struct label {
    internal @string s;
}

internal static @string String(this label l) { return l.s; }

internal partial struct ints_type /*dyn*/ {
    public nint X, Y;
}

internal static any ints() { return new ints_type(1, 2); }
internal partial struct one_type /*dyn*/ {
    public nint X;
}

internal static any one() { return new one_type(7); }
internal partial struct three_type /*dyn*/ {
    public nint X, Y, Z;
}

internal static any three() { return new three_type(1, 2, 3); }
// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object dynamicˢ = (@string)"dynamic"u8;

internal partial struct anyField_type /*dyn*/ {
    public any V;
}

internal static any anyField() { return new anyField_type(dynamicˢ); }
internal partial struct strField_type /*dyn*/ {
    public @string V;
}

internal static any strField() { return new strField_type("plain"); }
internal partial struct tagged_type /*dyn*/ {
    public nint X; /*`json:"x"`*/
}

internal static any tagged() {
    return new tagged_type(4);
}
internal partial struct unexported_type /*dyn*/ {
    internal @string a, b;
}

internal static any unexported() { return new unexported_type("p", "q"); }
internal partial struct named_type /*dyn*/ {
    public celsius T;
}

internal static any named() { return new named_type(1.5D); }
internal partial struct embedded_type /*dyn*/ {
    /*embed*/ internal label label;
}

internal static any embedded() { return new embedded_type(new label("in")); }
internal partial struct fieldNamedLabel_type /*dyn*/ {
    internal label label;
}

internal static any fieldNamedLabel() { return new fieldNamedLabel_type(new label("field")); }
internal partial struct arrays_type /*dyn*/ {
    public array<nint> A = new(2);
}

internal static any arrays() { return new arrays_type(array<nint>([8, 9])); }
internal partial struct nested_type_In /*dyn*/ {
    public nint N;
}

internal partial struct nested_type /*dyn*/ {
    public nested_type_In In;
}

internal static any nested() { return new nested_type(new nested_type_In(5)); }
internal partial struct funcs_type /*dyn*/ {
    public Func<nint, nint> F;
}

internal static any funcs() { return new funcs_type([GoFunc("funcs.func1")] (nint i) => i + 1); }
internal partial struct sendOnly_type /*dyn*/ {
    public channel/*<-*/<nint> C = channel/*<-*/<nint>.SendOnly;
}

internal static any sendOnly() { return new sendOnly_type(new channel<nint>(3).AsSendOnly()); }
internal partial struct containers_type /*dyn*/ {
    public slice<nint> S;
    public map<@string, nint> M;
    public ж<nint> P;
}

internal static any containers() {
    return new containers_type([1], new map<@string, nint>{["k"] = 2}, @new<nint>());
}
internal partial struct embeddedInterface_type /*dyn*/ {
    /*embed*/ internal error error;
    public nint N;
}

internal static any embeddedInterface() {
    return new embeddedInterface_type(errors.New("inner"), 3);
}
internal static any empty() { return new EmptyStruct(); }

internal partial struct localNamed_pair /*dyn*/ {
    public nint X, Y;
}

internal static any localNamed() {
    return new localNamed_pair(5, 6);
}

internal static void recovered(Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        fmt.Println("  recovered:", recover() != nil);
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_type /*dyn*/ {
    public nint X, Y;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public nint Y, X;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    internal nint x, y;
}

internal partial struct main_typeᴛ3 /*dyn*/ {
    public any V;
}

internal partial struct main_typeᴛ4 /*dyn*/ {
    public @string V;
}

internal partial struct main_typeᴛ5 /*dyn*/ {
    public nint V;
}

internal partial struct main_typeᴛ6 /*dyn*/ {
    public nint X;
}

internal partial struct main_typeᴛ7 /*dyn*/ {
    public nint X; /*`json:"x"`*/
}

internal partial struct main_typeᴛ8 /*dyn*/ {
    internal @string a, b;
}

internal partial struct main_typeᴛ9 /*dyn*/ {
    public float64 T;
}

internal partial struct main_typeᴛ10 /*dyn*/ {
    public celsius T;
}

internal partial struct main_typeᴛ11 /*dyn*/ {
    /*embed*/ internal label label;
}

internal partial struct main_typeᴛ12 /*dyn*/ {
    internal label label;
}

internal partial struct main_typeᴛ13 /*dyn*/ {
    /*embed*/ internal error error;
    public nint N;
}

internal partial struct main_typeᴛ14 /*dyn*/ {
    public array<nint> A = new(3);
}

internal partial struct main_typeᴛ15 /*dyn*/ {
    public array<nint> A = new(2);
}

internal partial struct main_typeᴛ16_In /*dyn*/ {
    public nint N;
}

internal partial struct main_typeᴛ16 /*dyn*/ {
    public main_typeᴛ16_In In;
}

internal partial struct main_typeᴛ17_In /*dyn*/ {
    public nint M;
}

internal partial struct main_typeᴛ17 /*dyn*/ {
    public main_typeᴛ17_In In;
}

internal partial struct main_typeᴛ18 /*dyn*/ {
    public Func<nint, nint> F;
}

internal partial struct main_typeᴛ19 /*dyn*/ {
    public Func<nint, @string> F;
}

internal partial struct main_typeᴛ20 /*dyn*/ {
    public channel<nint> C;
}

internal partial struct main_typeᴛ21 /*dyn*/ {
    public channel/*<-*/<nint> C = channel/*<-*/<nint>.SendOnly;
}

internal partial struct main_typeᴛ22 /*dyn*/ {
    public slice<nint> S;
    public map<@string, nint> M;
    public ж<nint> P;
}

internal partial struct main_pair /*dyn*/ {
    public nint X, Y;
}

internal static void main() {
    {
        var (v, okΔ1) = ints()._<main_type>(ᐧ); if (okΔ1) {
            fmt.Println("same", v.X, v.Y);
        }
    }
    var (_, ok) = ints()._<main_typeᴛ1>(ᐧ);
    fmt.Println("reordered", ok);
    (_, ok) = one()._<main_type>(ᐧ);
    fmt.Println("extra field asked", ok);
    (_, ok) = three()._<main_type>(ᐧ);
    fmt.Println("field left out", ok);
    (_, ok) = ints()._<main_typeᴛ2>(ᐧ);
    fmt.Println("other case", ok);
    (_, ok) = strField()._<main_typeᴛ3>(ᐧ);
    fmt.Println("string as any", ok);
    (_, ok) = anyField()._<main_typeᴛ4>(ᐧ);
    fmt.Println("any as string", ok);
    (var a, ok) = anyField()._<main_typeᴛ3>(ᐧ);
    fmt.Println("any as any", a.V, ok);
    (_, ok) = strField()._<main_typeᴛ5>(ᐧ);
    fmt.Println("string as int", ok);
    (_, ok) = tagged()._<main_typeᴛ6>(ᐧ);
    fmt.Println("tag dropped", ok);
    (_, ok) = one()._<main_typeᴛ7>(ᐧ);
    fmt.Println("tag added", ok);
    (var t, ok) = tagged()._<main_typeᴛ7>(ᐧ);
    fmt.Println("same tag", t.X, ok);
    (var u, ok) = unexported()._<main_typeᴛ8>(ᐧ);
    fmt.Println("unexported", u.a, u.b, ok);
    (_, ok) = named()._<main_typeᴛ9>(ᐧ);
    fmt.Println("defined type as its base", ok);
    (var n, ok) = named()._<main_typeᴛ10>(ᐧ);
    fmt.Println("defined type", n.T, ok);
    (var e, ok) = embedded()._<main_typeᴛ11>(ᐧ);
    fmt.Println("embedded", e.s, ok);
    (_, ok) = fieldNamedLabel()._<main_typeᴛ11>(ᐧ);
    fmt.Println("field as embedded", ok);
    (_, ok) = embedded()._<main_typeᴛ12>(ᐧ);
    fmt.Println("embedded as field", ok);
    (var w, ok) = embeddedInterface()._<main_typeᴛ13>(ᐧ);
    fmt.Println("embedded interface", w.error.Error(), w.N, ok);
    (_, ok) = arrays()._<main_typeᴛ14>(ᐧ);
    fmt.Println("array length", ok);
    var held = arrays();
    (var r, ok) = held._<main_typeᴛ15>(ᐧ);
    r.A[0]++;
    fmt.Println("array", r.A.Clone(), ok, held);
    (var @in, ok) = nested()._<main_typeᴛ16>(ᐧ);
    fmt.Println("nested", @in.In.N, ok);
    (_, ok) = nested()._<main_typeᴛ17>(ᐧ);
    fmt.Println("nested other name", ok);
    (var f, ok) = funcs()._<main_typeᴛ18>(ᐧ);
    fmt.Println("func", ok, f.F(1));
    (_, ok) = funcs()._<main_typeᴛ19>(ᐧ);
    fmt.Println("func other result", ok);
    (_, ok) = sendOnly()._<main_typeᴛ20>(ᐧ);
    fmt.Println("channel direction", ok);
    (var s, ok) = sendOnly()._<main_typeᴛ21>(ᐧ);
    fmt.Println("channel", cap(s.C), ok);
    (var c, ok) = containers()._<main_typeᴛ22>(ᐧ);
    fmt.Println("containers", c.S, c.M, c.P.Value, ok);
    (_, ok) = empty()._<EmptyStruct>(ᐧ);
    fmt.Println("empty", ok);
    (_, ok) = one()._<EmptyStruct>(ᐧ);
    fmt.Println("one as empty", ok);
    (_, ok) = empty()._<main_typeᴛ6>(ᐧ);
    fmt.Println("empty as one", ok);
    (_, ok) = localNamed()._<main_type>(ᐧ);
    fmt.Println("local defined type", ok);
    (_, ok) = ints()._<main_pair>(ᐧ);
    fmt.Println("as a local defined type", ok);
    (_, ok) = localNamed()._<main_pair>(ᐧ);
    fmt.Println("as another local defined type", ok);

    foreach (var (_, x) in range(slice<any>([ints(), one(), three(), strField(), anyField(), localNamed(), nested(), empty(), arrays()]))) {
        switch (x.type()) {
        case {} ᴛ0 when ᴛ0._<main_type>(out var _): {
            fmt.Print("no binding, ");
            break;
        }}

        switch (x.type()) {
        case {} Δv when Δv._<main_type>(out var v): {
            fmt.Println("case X, Y", v.X, v.Y);
            break;
        }
        case {} Δv when Δv._<main_typeᴛ6>(out var v): {
            fmt.Println("case X", v.X);
            break;
        }
        case {} Δv when Δv._<main_typeᴛ3>(out var v): {
            fmt.Println("case V any", v.V);
            break;
        }
        case {} Δv when Δv._<main_typeᴛ4>(out var v): {
            fmt.Println("case V string", v.V);
            break;
        }
        case {} Δv when Δv._<main_typeᴛ16>(out var v): {
            fmt.Println("case In", v.In.N);
            break;
        }
        case main_pair v: {
            fmt.Println("case pair");
            break;
        }
        case EmptyStruct v: {
            fmt.Println("case empty");
            break;
        }
        case {} ᴛ0 when ᴛ0._<main_typeᴛ15>(out var _):
        case {} ᴛ1 when ᴛ1._<main_typeᴛ18>(out var _): {
            var v = x;
            fmt.Println("case A or F");
            break;
        }
        default: {
            var v = x;
            fmt.Println("default", v);
            break;
        }}
    }

    recovered([GoFunc("main.func1")] () => {
        fmt.Println(ints()._<main_type>().Y);
    });
    recovered([GoFunc("main.func2")] () => {
        fmt.Println(ints()._<main_typeᴛ1>().Y);
    });
    recovered([GoFunc("main.func3")] () => {
        fmt.Println(one()._<main_type>().Y);
    });
    recovered([GoFunc("main.func4")] () => {
        fmt.Println(strField()._<main_typeᴛ3>().V);
    });
}

} // end main_package
