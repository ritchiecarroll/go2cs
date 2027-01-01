global using Alias = System.Func<go.@string, go.error>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using hooks = DefinedFuncTypeIdentity.hooks_package;
using DefinedFuncTypeIdentity;
using ꓸꓸꓸF = variadic<main_package.F>;

partial class main_package {

public delegate error F(@string _);

public delegate nint G(nint _);

public static partial nint Twice(this G g, nint x) { return g(g(x)); }

partial struct holder {
    internal F f;
    internal slice<F> fs;
}

internal static partial void show(@string label, any v) {
    var t = reflect.TypeOf(v);
    fmt.Printf("%s: %%T=%T name=%q string=%q kind=%v\n"u8, label, v, t.Name(), t.String(), t.Kind());
}

internal static partial @string takeF(F f) { return fmt.Sprint(f("x") == nil); }
internal static partial @string takePlain(Func<@string, error> f) { return fmt.Sprint(f("y") == nil); }
internal static F retF(Func<@string, error> plain) { return (plain is {} fnᴛ1 ? new F(fnᴛ1) : null); }
internal static Func<@string, error> retPlain(F f) { return (f is {} fnᴛ1 ? new Func<@string, error>(fnᴛ1) : null); }

internal static nint variadicF(params ꓸꓸꓸF fsʗp) {
    var fs = fsʗp.sslice();

    return len(fs);
}

internal static @string generic<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T"u8, (v).OrTypedNilOf());
}

partial struct stringer {
    internal @string s;
}

internal static (nint, F) pairF() { return (1, [GoFunc("pairF.func1")] (@string _) => default); }

internal static partial @string /*out*/ deferF(F f) { @string @out = default; GoFrame ᒐ = default; try {
    defer((f is {} fnᴛ1 ? new Func<@string, error>(fnᴛ1) : null), (@string)"deferred", ref ᒐ);
    @out = "deferred call";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

partial struct node {
    internal nint v;
}

internal static nint add(this ref node n, nint x) { return n.v + x; }
internal static nint mul(this ref node n, nint x) { return n.v * x; }

internal delegate nint handler(ж<node> _Δp0, nint _Δp1);

internal static error check(this stringer s, @string _) { return default; }

internal static partial void main() {
    F f = [GoFunc("main.func1")] (@string _Δp0) => default;
    var plain = [GoFunc("main.func2")] error (@string _Δp0) => default;

    show("F", (f).OrTypedNilFunc());
    F nilF = default;
    show("nil F", (nilF).OrTypedNilFunc());
    show("hooks.Handler", new hooks.Handler([GoFunc("main.func3")] (nint x) => x));
    show("G", new G([GoFunc("main.func4")] (nint x) => x));
    show("Alias", (((Alias)plain)).OrTypedNilFunc());
    show("unnamed", (plain).OrTypedNilFunc());

    any i = (f).OrTypedNilFunc();
    var (_, isF) = i._ᶠ<F>(ᐧ);
    var (_, isPlain) = i._ᶠ<Func<@string, error>>(ᐧ);
    fmt.Println("assert F", isF, "assert unnamed", isPlain);

    switch (i.type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<Func<@string, error>>(out var _): {
        fmt.Println("switch: unnamed");
        break;
    }
    case {} ᴛ0 when ᴛ0._ᶠ<F>(out var _): {
        fmt.Println("switch: F");
        break;
    }}

    F a = (plain is {} fnᴛ1 ? new F(fnᴛ1) : null);
    Func<@string, error> b = (f is {} fnᴛ2 ? new Func<@string, error>(fnᴛ2) : null);
    fmt.Println("assign", a("") == nil, b("") == nil);
    fmt.Println("argument", takeF((plain is {} fnᴛ3 ? new F(fnᴛ3) : null)), takePlain((f is {} fnᴛ4 ? new Func<@string, error>(fnᴛ4) : null)));
    fmt.Println("return", retF(plain)("") == nil, retPlain(f)("") == nil);
    var h = new holder(f: (plain is {} fnᴛ5 ? new F(fnᴛ5) : null), fs: [(plain is {} fnᴛ6 ? new F(fnᴛ6) : null), f]);
    fmt.Println("composite", h.f("") == nil, len(h.fs));
    var ch = new channel<F>(1);
    ch.ᐸꟷ((plain is {} fnᴛ7 ? new F(fnᴛ7) : null));
    fmt.Println("channel", (ᐸꟷ(ch))("") == nil);
    var fs = append(slice<F>([]), (plain is {} fnᴛ8 ? new F(fnᴛ8) : null), f);
    fmt.Println("append", len(fs), variadicF((plain is {} fnᴛ9 ? new F(fnᴛ9) : null), f), variadicF(fs.ꓸꓸꓸ));
    fmt.Println("generic", generic(f), generic(plain), generic<F>((plain is {} fnᴛ10 ? new F(fnᴛ10) : null)));
    var s = new stringer("m");

    var sʗ1 = s;
    F mv = [GoWrapper("stringer.check-fm")] (@string p1) => sʗ1.check(p1);
    var evalᴛ1 = mv("") == nil;
    var sʗ2 = s;
    fmt.Println("method value", evalᴛ1, new F([GoWrapper("stringer.check-fm")] (@string p1) => sʗ2.check(p1))("") == nil);
    F lit = [GoFunc("main.func5")] (@string _Δp0) => fmt.Errorf("lit"u8);
    fmt.Println("func literal", lit("").Error());
    F none = default;
    fmt.Println("nil", none == nil, f != nil);
    fmt.Println("conversion", (plain is {} fnᴛ11 ? new F(fnᴛ11) : null)("") == nil, (f is {} fnᴛ12 ? new Func<@string, error>(fnᴛ12) : null)("") == nil);

    nint n = default;
    Func<@string, error> cancel = default;
    (n, var cancelᴛ1) = pairF();
    cancel = (cancelᴛ1 is {} fnᴛ13 ? new Func<@string, error>(fnᴛ13) : null);
    fmt.Println("tuple", n, cancel("") == nil);
    fmt.Println("defer", deferF(f));
    var table = new array<handler>(3){[1] = new handler(((Func<ж<node>, nint, nint>)(main_package.add))), [2] = new handler(((Func<ж<node>, nint, nint>)(main_package.mul)))};
    var byName = new map<@string, F>{["plain"] = (plain is {} fnᴛ14 ? new F(fnᴛ14) : null), ["f"] = f};
    fmt.Println("keyed", table[1](Ꮡ(new node(2)), 3), table[2](Ꮡ(new node(2)), 3), table[0] == nil, byName["plain"]("") == nil, len(byName));

    fmt.Println("hooks", hooks.Apply([GoFunc("main.func6")] (nint x) => x * 3, 2), hooks.Raw(((hooks.Make(5)) is {} fnᴛ15 ? new Func<nint, nint>(fnᴛ15) : null), 1), hooks.Apply(hooks.Make(1), 1));

    Alias al = (f is {} fnᴛ16 ? new Alias(fnᴛ16) : null);
    fmt.Println("alias", al("") == nil);
    G g = [GoFunc("main.func7")] (nint x) => x + 1;
    fmt.Println("method type", g.Twice(1));

    methodValueLocals();
    stateLocals();
    storeValues();
}

} // end main_package
