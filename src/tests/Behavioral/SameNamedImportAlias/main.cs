namespace go;

using errors = errors_package;
using fmt = fmt_package;
using ersatz = SameNamedImportAlias.ersatz_package;
using ersatz0 = SameNamedImportAlias.other.ersatz_package;
using SameNamedImportAlias;
using SameNamedImportAlias.other;

partial class main_package {

internal static ersatzꓸReturn one(any x) {
    var (r, _) = x._<ersatzꓸReturn>(ᐧ);
    return r;
}

internal static ersatzꓸReturn two(any x) {
    var (r, _) = x._<ersatzꓸReturn>(ᐧ);
    return r;
}

internal static partial (nint, @string) fn(Func<nint, nint> f, Func<@string, @string> g) { return (f(1), g("a")); }

internal static @string kind(any x) {
    switch (x.type()) {
    case ersatz.ID v: {
        return fmt.Sprint("id1 ", (nint)v);
    }
    case ersatz0.ID v: {
        return "id2 "u8 + ((@string)v);
    }
    case ersatz0.Token v: {
        return fmt.Sprint("tok ", v.T);
    }
    case ж<ersatz.Err> _:
    case ж<ersatz0.Err> _: {
        var v = x;
        return fmt.Sprint(v);
    }
    case {} Δv when Δv._<object>(out var v): {
        return "any";
    }}
    return "nil";
}

partial struct nm {
}

internal static @string Name(this nm _) { return "nm"; }

internal static partial void main() {
    fmt.Println(one((nint)1), two((nint)2), ersatz.Of(1), ersatz0.Of(1), new ersatz.List(new nint[]{1}.slice()), new ersatz0.List(new @string[]{"a"}.slice()));
    var (ᴛ1, ᴛ2) = fn([GoFunc("main.func1")] (nint i) => i + 1, [GoFunc("main.func2")] (@string s) => s + "b"u8);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(global::go.golib.DeclaredType.Of(slice<ersatzꓸReturn>([(nint)1]), typeof(slice<go.SameNamedImportAlias.ersatz_package.Returnᴅ>)), global::go.golib.DeclaredType.Of(slice<ersatzꓸReturn>([(@string)"x"]), typeof(slice<go.SameNamedImportAlias.other.ersatz_package.Returnᴅ>)), global::go.golib.DeclaredType.Of(new map<ersatzꓸAny, ersatzꓸAny>{[(nint)1] = (nint)2}, typeof(map<go.SameNamedImportAlias.ersatz_package.Anyᴅ, go.SameNamedImportAlias.other.ersatz_package.Anyᴅ>)));
    fmt.Println(kind((ersatz.ID)1), kind((ersatz0.ID)(@string)"s"), kind(new ersatz0.Token(T: 3)), kind(Ꮡ(new ersatz.Err(Msg: "m"))), kind(Ꮡ(new ersatz0.Err(Msg: "m"))), kind(2.5D), kind(default));
    ersatzꓸNum n = 3;
    ersatzꓸNum m = n;
    var (a, ok) = ((any)new nm())._<ersatz.Named>(ᐧ);
    var (b, ok2) = ((any)new nm())._<ersatz0.Named>(ᐧ);
    fmt.Println(m, a.Name(), ok, b.Name(), ok2);
    ref var e1 = ref heap<ж<ersatz.Err>>(out var Ꮡe1);
    error err = fmt.Errorf("w: %w"u8, Ꮡ(new ersatz.Err(Msg: "z")));
    fmt.Println(errors.As(err, Ꮡe1), e1.OrTypedNil());
    (var x, ok) = ((any)(nint)1)._<ersatzꓸAny>(ᐧ);
    var y = ((any)(@string)("q"u8))._<ersatzꓸAny>();
    fmt.Println(x, ok, y);
}

} // end main_package
