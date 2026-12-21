namespace go;

using fmt = fmt_package;
using slots = GenericInPlaceInterfaceCrossPackage.slots_package;
using GenericInPlaceInterfaceCrossPackage;

partial class main_package {

partial struct ints {
    internal nint n;
}

internal static nint Get(this ref ints i) { return i.n; }

partial struct word /*@string*/;

internal static @string Get(this word w) { return (@string)w; }

partial struct names /*map[@string, nint]*/;

internal static (nint, bool) Lookup(this names n, @string key) {
    var (v, ok) = n[key, ꟷ];
    return (v, ok);
}

partial struct cell<T> {
    internal T v;
}

internal static T Get<T>(this ref cell<T> c) { return c.v.ΔCopy(); }

partial interface Getter<T> {
    T Get();
}

internal static slots.Held<T> hold<T>(T v) {
    return new slots.Held<T>(Src: new cellжHeld_Src<T>(Ꮡ(new cell<T>(v.ΔCopy()))));
}

internal partial interface pass_s<T> /*dyn*/ {
    T Get();
}

internal static T pass<T>(pass_s<T> s) { return slots.Read<T>(pass_sᴠRead_s<T>.ᐧFrom(s)); }

internal static partial T through<T>(Getter<T> s) { return slots.Wrap<T>(GetterᴠWrap_s<T>.ᐧFrom(s)).Src.Get(); }

internal partial interface main_g /*dyn*/ {
    nint Get();
}

internal static partial void main() {
    var h = new slots.Held<nint>(Src: new intsжHeld_Src(Ꮡ(new ints(1))));
    fmt.Println(h.Src.Get(), slots.Read<nint>(new intsжRead_s(Ꮡ(new ints(2)))));
    fmt.Println(slots.Read<@string>((word)(@string)"w"), slots.Wrap<@string>((word)(@string)"x").Src.Get());

    var t = new slots.Table<@string, nint>(Src: new names(new map<@string, nint>{["a"] = 3}));
    var (v, ok) = t.Src.Lookup((@string)"a");
    fmt.Println(v, ok);

    fmt.Println(hold<@string>((@string)"s").Src.Get(), hold<nint>(4).Src.Get(), pass<nint>(new intsжpass_s(Ꮡ(new ints(5)))), through<nint>(new intsжGetter(Ꮡ(new ints(6)))));

    main_g g = new intsжmain_g(Ꮡ(new ints(7)));
    h.Src = main_gᴠHeld_Src.ᐧFrom(g);
    fmt.Println(h.Src.Get(), slots.Read<nint>(main_gᴠRead_s.ᐧFrom(g)));

    g = slots_Held_Srcᴠmain_g.ᐧFrom(h.Src);
    fmt.Println(g.Get(), AreEqual(g, h.Src));

    Getter<nint> n = slots_Held_SrcᴠGetter<nint>.ᐧFrom(h.Src);
    h.Src = GetterᴠHeld_Src<nint>.ᐧFrom(n);
    fmt.Println(n.Get(), h.Src._<ж<ints>>().n);

    var (s, okΔ1) = ((any)(Ꮡ(new ints(8))))._<main_g>(ᐧ); if (okΔ1) {
        h.Src = main_gᴠHeld_Src.ᐧFrom(s);
    }
    fmt.Println(h.Src.Get());
}

} // end main_package
