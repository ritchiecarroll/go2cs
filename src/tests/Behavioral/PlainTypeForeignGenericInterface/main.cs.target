namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using lib = PlainTypeForeignGenericInterface.lib_package;
using Δio = io_package;
using PlainTypeForeignGenericInterface;
using System.Runtime.InteropServices;

partial class main_package {

partial interface Option<T> {
    @string Name();
}
partial interface Reader<T> :
    Δio.Reader
{
    nint Len();
}
partial struct None {
}

public static @string Name(this None _) { return "none"; }

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Embeds {
    [FieldOffset(0)] /*embed*/ public readonly None None;
    [FieldOffset(0)] internal nint n;
}
partial struct EmbedsPtr {
    /*embed*/ public ж<PlainTypeForeignGenericInterface.lib_package.Node> Node;
}
public delegate @string Fn();

public static partial @string Name(this Fn f) { return "fn "u8 + f(); }

partial struct List /*[]nint*/;

public static @string Name(this List l) { return fmt.Sprint("list", len(l)); }

partial struct Table /*map[@string, nint]*/;

public static @string Name(this Table t) { return fmt.Sprint("table", len(t)); }

partial interface Namer {
    @string Name();
}

internal static Option<T> foreignValue<T>() { return new lib_NamedᴠOption<T>(new lib.Named(N: "v")); }
internal static Option<T> foreignPointer<T>(ж<lib.Node> n) { return new lib_NodeжOption<T>(n); }
internal static lib.Option<T> foreignIface<T>() { return new Noneᴠlib_Option<T>(new None()); }
internal static lib.Option<T> foreignBoth<T>() { return new lib_Namedᴠlib_Option<T>(new lib.Named(N: "both")); }
internal static lib.Option<T> foreignBothPtr<T>(ж<lib.Node> n) { return new lib_Nodeжlib_Option<T>(n); }
internal static Option<slice<T>> composite<T>() { return new NoneᴠOption<slice<T>>(new None()); }
internal static lib.Keyed<K, map<K, V>> mapped<K, V>() { return new NoneᴠKeyed<K, map<K, V>>(new None()); }
internal static Option<Func<T, T>> fnComposite<T>() { return new NoneжOption<Func<T, T>>(Ꮡ(new None())); }
internal static Reader<T> reader<T>(ж<bytes.Buffer> b) { return new bytes_BufferжReader<T>(b); }
internal static Option<T> embeds<T>() { return new EmbedsᴠOption<T>(new Embeds(n: 1)); }
internal static Option<T> embedsPtr<T>(ж<lib.Node> n) { return new EmbedsPtrᴠOption<T>(new EmbedsPtr(n)); }
internal static Option<T> fn<T>() { return new FnᴠOption<T>(new Fn([GoFunc("fn[...].func1")] () => "x")); }
internal static Option<T> lst<T>() { return new ListᴠOption<T>(new List(new nint[]{1, 2}.slice())); }
internal static Option<T> tbl<T>() { return new TableᴠOption<T>(new Table(new map<@string, nint>{["a"] = 1})); }

partial struct S<T> {
    internal Option<T> inner;
}

internal static void set<T>(this ref S<T> s) { s.inner = new NoneᴠOption<T>(new None()); }
internal static S<T> lit<T>(this S<T> s) { return new S<T>(inner: new NoneᴠOption<T>(new None())); }

internal partial interface local_getter<T> /*dyn*/ {
    @string Name();
}

internal partial struct local_loc<T> /*dyn*/ {
}

internal static partial @string local<T>(T v) {
    v = v.ΔCopy();

    local_getter<T> g = new Noneᴠlocal_getter<T>(new None());
    _ = new local_loc<T>();
    _ = v;
    return g.Name();
}

internal static (Option<T>, bool) assertAny<T>(any v) {
    var (o, ok) = v._<Option<T>>(ᐧ);
    return (o, ok);
}

internal static void send<T>(channel<Option<T>> c, map<@string, Option<T>> m) {
    c.ᐸꟷ(new NoneᴠOption<T>(new None()));
    m["a"] = new NoneᴠOption<T>(new None());
    m["b"] = new NoneжOption<T>(Ꮡ(new None()));
}

internal static partial @string /*n*/ variadic<T>(params variadic<Option<T>> osʗp) {
    @string n = default;
    var os = osʗp.sslice();

    foreach (var (_, o) in range(os)) {
        n += o.Name() + ","u8;
    }
    return n;
}
internal static @string callVariadic<T>() {
    return variadic<T>(new NoneᴠOption<T>(new None()), new FnᴠOption<T>(new Fn([GoFunc("callVariadic[...].func1")] () => "y")), new ListᴠOption<T>(new List(new nint[]{}.slice())));
}

internal static (Option<T> o, error e) cond<T>(bool b) { Option<T> o = default; error e = default; GoFrame ᒐ = default; try {
    defer([GoFunc("cond[...].func1")] () => {
        var r = recover(); if (r != nil) {
            o = new NoneᴠOption<T>(new None());
        }
    }, ref ᒐ);
    if (b) {
        throw panic("x");
    }
    (o, e) = (default, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (o, e); }

internal static (bool, bool) eq<T>(Option<T> o) { return (AreEqual(o, new None()), AreEqual(o, ((Option<T>)new NoneᴠOption<T>(new None())))); }

internal static @string sw<T>(Option<T> o) {
    switch (o) {
    case var ᴛ when AreEqual(ᴛ, new None()): {
        return "is none";
    }}

    switch (o.type()) {
    case lib.Named v: {
        return "named "u8 + v.N;
    }
    case ж<lib.Node> v: {
        return "node";
    }
    case {} Δv when Δv._ᶠ<Fn>(out var v): {
        return "fn";
    }}
    return "?";
}

internal static partial void main() { GoFrame ᒐ = default; try {
    var n = Ꮡ(new lib.Node());
    fmt.Println(foreignValue<nint>().Name(), foreignPointer<nint>(n).Name(), n.N);
    fmt.Println(foreignIface<nint>().Name(), foreignBoth<@string>().Name(), foreignBothPtr<@string>(n).Name(), n.N);
    fmt.Println(composite<nint>().Name(), mapped<@string, nint>().Name(), fnComposite<nint>().Name());
    var r = reader<nint>(bytes.NewBufferString("hello"));
    var b = new slice<byte>(3);
    r.Read(b);
    var evalᴛ1 = r.Len();
    fmt.Println((@string)b, evalᴛ1);
    var evalᴛ2 = embeds<nint>();
    var evalᴛ3 = evalᴛ2.Name();
    var evalᴛ4 = embedsPtr<nint>(n);
    var evalᴛ5 = evalᴛ4.Name();
    var evalᴛ6 = fn<nint>();
    var evalᴛ7 = evalᴛ6.Name();
    var evalᴛ8 = lst<nint>();
    var evalᴛ9 = evalᴛ8.Name();
    var evalᴛ10 = tbl<bool>();
    var evalᴛ11 = evalᴛ10.Name();
    fmt.Println(evalᴛ3, evalᴛ5, n.N, evalᴛ7, evalᴛ9, evalᴛ11);
    var s = new S<nint>();
    s.set();
    var evalᴛ12 = s.inner.Name();
    var evalᴛ13 = s.lit();
    var evalᴛ14 = evalᴛ13.inner.Name();
    var evalᴛ15 = s.lit();
    fmt.Println(evalᴛ12, evalᴛ14, s == evalᴛ15, local<nint>(1));
    var (o, ok) = assertAny<nint>(new None());
    fmt.Println(o, ok);
    (o, ok) = assertAny<nint>(n.OrTypedNil());
    fmt.Println(o.Name(), ok);
    var (c, m) = (new channel<Option<nint>>(1), new map<@string, Option<nint>>{});
    send(c, m);
    fmt.Println((ᐸꟷ(c)).Name(), m["a"].Name(), m["b"].Name(), AreEqual(m["a"], new None()), AreEqual(m["b"], new None()));
    fmt.Println(callVariadic<nint>());
    var (ᴛ1, ᴛ2) = cond<nint>(true);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = eq<nint>(embeds<nint>());
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = eq<nint>(new None());
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(sw<nint>(new None()), sw<nint>(foreignValue<nint>()), sw<nint>(foreignPointer<nint>(n)), sw<nint>(fn<nint>()));
    fmt.Println(AreEqual(foreignPointer<nint>(n), foreignPointer<nint>(n)), AreEqual(foreignPointer<nint>(n), ((Option<nint>)new lib_NodeжOption(n))), AreEqual(((any)foreignBothPtr<nint>(n)), ((any)n.OrTypedNil())));
    fmt.Printf("%T %T %T %T\n"u8, foreignValue<nint>(), foreignPointer<nint>(n), lst<nint>(), composite<nint>());
    defer([GoFunc("main.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    fmt.Println((foreignValue<nint>()._ᶠ<Option<nint>, Fn>()).OrTypedNilFunc());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
