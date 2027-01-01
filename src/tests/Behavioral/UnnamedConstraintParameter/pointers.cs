namespace go;

using fmt = fmt_package;
using lib = UnnamedConstraintParameter.lib_package;
using UnnamedConstraintParameter;

partial class main_package {

partial struct item {
    internal @string s;
}

internal static @string Name(this ж<item> Ꮡi) {
    ref var i = ref Ꮡi.DerefOrNull();

    if (Ꮡi == nil) {
        return "nil item";
    }
    i.s += "."u8;
    return "item"u8 + i.s;
}

partial struct outer {
    /*embed*/ internal ж<item> item;
    internal nint n;
}
partial struct box<E> {
    internal E e;
}

internal static @string Name<E>(this ref box<E> b) { return fmt.Sprintf("box %T"u8, (b.e.ΔCopy()).OrTypedNilOf()); }

partial struct val {
    internal nint n;
}

internal static @string Name(this val v) { return fmt.Sprint("val ", v.n); }

public static partial @string /*s*/ Names<T, U, TΔMarker>(U u, params variadic<T> tsʗp)
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    @string s = default;
    var ts = tsʗp.sslice();

    foreach (var (_, t) in range(ts)) {
        s += TΔMarker.Name(t) + ";"u8;
    }
    return s;
}
public static T First<T, U>(U u, slice<T> ts) { return ts[0].ΔCopy(); }
public static partial @string Identity<T, U, TΔMarker>(T t, U u)
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    t = t.ΔCopy();

    Marker<U> m = ((any)(t.ΔCopy()).OrTypedNilOf())?._<Marker<U>>();
    var (_, isItem) = ((any)(t.ΔCopy()).OrTypedNilOf())._<ж<item>>(ᐧ);
    var (_, other) = ((any)(t.ΔCopy()).OrTypedNilOf())._<Marker<bool>>(ᐧ);
    var tʗ1 = t.ΔReceiver();
    var f = [GoWrapper("Identity[...].func1")] () => TΔMarker.Name(tʗ1);
    return m.Name() + fmt.Sprint(isItem, other) + f();
}

partial struct Reg<T, U> {
    internal map<U, T> m;
}

public static void Put<T, U>(this ref Reg<T, U> r, U u, T t) {
    u = u.ΔCopy();

    r.m[u] = t.ΔCopy();
}

public static (T, bool) Get<T, U>(this ref Reg<T, U> r, U u) {
    var (t, ok) = r.m[u, ꟷ].ΔCopy();
    return (t, ok);
}

internal static partial void pointers() {
    var i = Ꮡ(new item("x"));
    var b = Ꮡ(new box<nint>(1));
    var v = Ꮡ(new val(7));
    var o = Ꮡ(new outer(i, 2));
    fmt.Println(Pass<ж<item>, nint, MarkerΔshapeDyn<ж<item>, nint>, lib.MarkerΔshapeDyn<ж<item>, nint>>(i, 1), Pass<ж<item>, @string, MarkerΔshapeDyn<ж<item>, @string>, lib.MarkerΔshapeDyn<ж<item>, @string>>(i, (@string)"s"), i.s);
    fmt.Println(Pass<ж<box<nint>>, nint, MarkerΔshapeDyn<ж<box<nint>>, nint>, lib.MarkerΔshapeDyn<ж<box<nint>>, nint>>(b, 1), Pass<ж<box<nint>>, @string, MarkerΔshapeDyn<ж<box<nint>>, @string>, lib.MarkerΔshapeDyn<ж<box<nint>>, @string>>(b, (@string)"s"));
    fmt.Println(NameOf<ж<val>, nint, MarkerΔshapeDyn<ж<val>, nint>>(v, 1), NameOf<ж<val>, @string, MarkerΔshapeDyn<ж<val>, @string>>(v, (@string)"s"), NameOf<val, @string, MarkerΔshapeOf<val, @string>>(v.Value, (@string)"s"), NameOf<ж<outer>, nint, MarkerΔshapeDyn<ж<outer>, nint>>(o, 1), NameOf<outer, @string, MarkerΔshapeOf<outer, @string>>(o.Value, (@string)"s"), i.s);
    fmt.Println(Names<ж<item>, @string, MarkerΔshapeDyn<ж<item>, @string>>((@string)"u", i, i), Names<ж<box<nint>>, nint, MarkerΔshapeDyn<ж<box<nint>>, nint>>(1, b), Names<ж<item>, @string, MarkerΔshapeDyn<ж<item>, @string>>((@string)"u", (ж<item>)(nil)), i.s);
    fmt.Println(First((@string)"s", slice<ж<item>>([i])) == i, First<ж<box<nint>>, nint>(1, slice<ж<box<nint>>>([b])) == b);
    fmt.Println(Identity<ж<item>, nint, MarkerΔshapeDyn<ж<item>, nint>>(i, 1), Identity<ж<box<nint>>, @string, MarkerΔshapeDyn<ж<box<nint>>, @string>>(b, (@string)"s"), i.s);
    var r = Ꮡ(new Reg<ж<item>, @string>(new map<@string, ж<item>>{}));
    r.Put((@string)"a", i);
    var (g, ok) = r.Get((@string)"a");
    var (z, no) = r.Get((@string)"z");
    fmt.Println(g == i, ok, z == nil, no);
    fmt.Println(lib.New<ж<item>, nint, lib.MarkerΔshapeDyn<ж<item>, nint>>(i, (nint)1).Say(), lib.New<ж<box<nint>>, @string, lib.MarkerΔshapeDyn<ж<box<nint>>, @string>>(b, (@string)"s").Say(), lib.New<ж<item>, @string, lib.MarkerΔshapeDyn<ж<item>, @string>>(i, (@string)"s").ΔT == i);
    fmt.Printf("%T %T\n"u8, r.OrTypedNil(), lib.New<ж<box<nint>>, @string, lib.MarkerΔshapeDyn<ж<box<nint>>, @string>>(b, (@string)"s").OrTypedNil());
    fmt.Println(lib.NameOf<ж<lib.Box<nint>>, @string, lib.MarkerΔshapeDyn<ж<lib.Box<nint>>, @string>>(Ꮡ(new lib.Box<nint>(1)), (@string)"s"), NameOf<ж<lib.Box<nint>>, @string, MarkerΔshapeDyn<ж<lib.Box<nint>>, @string>>(Ꮡ(new lib.Box<nint>(1)), (@string)"s"));
    var h = NameOf<ж<item>, @string, MarkerΔshapeDyn<ж<item>, @string>>;
    fmt.Println(h(i, "s"), i.s);
    func([GoFunc("pointers.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("pointers.func1.1")] () => {
            fmt.Println("recovered", recover() != nil);
        }, ref ᒐ);
        ж<val> np = default;
        fmt.Println(NameOf<ж<val>, nint, MarkerΔshapeDyn<ж<val>, nint>>(np, 1));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
