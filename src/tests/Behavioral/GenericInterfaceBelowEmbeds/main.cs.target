namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Getter<T> {
    T Get();
    void Set(T v);
}

partial interface Namer {
    @string Name();
}

partial struct cell<T> {
    internal T v;
}

internal static T Get<T>(this ref cell<T> c) { return c.v.ΔCopy(); }
internal static void Set<T>(this ref cell<T> c, T v) { global::go.golib.GoValueAssign.CopyInto(ref c.v, v); }

partial struct tag {
    internal @string s;
}

internal static @string Name(this tag t) { return "tag "u8 + t.s; }

partial struct @base<T> {
    internal nint n;
    /*embed*/ public Getter<T> Getter;
    /*embed*/ public Namer Namer;
}

// Go method set entry for the promoted 'Getter.Get()' - provided ONLY by the embedded
// interface field in *@base's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static T Get<T>(this @base<T> recvᴛ) => recvᴛ.Getter.Get();

// Go method set entry for the promoted 'Getter.Set()' - provided ONLY by the embedded
// interface field in *@base's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static void Set<T>(this @base<T> recvᴛ, T v) => recvᴛ.Getter.Set(v);

partial struct middle<T> {
    internal nint pad;
    /*embed*/ internal @base<T> @base;
}

// Go method set entry for the promoted 'Getter.Get()' - selected through an interface embedded
// below a struct embed of middle; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static T Get<T>(this middle<T> recvᴛ) => recvᴛ.Getter.Get();

// Go method set entry for the promoted 'Getter.Set()' - selected through an interface embedded
// below a struct embed of middle; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static void Set<T>(this middle<T> recvᴛ, T v) => recvᴛ.Getter.Set(v);

partial struct outer<T> {
    internal @string pad2;
    /*embed*/ internal middle<T> middle;
}

// Go method set entry for the promoted 'Getter.Get()' - selected through an interface embedded
// below a struct embed of outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static T Get<T>(this outer<T> recvᴛ) => recvᴛ.Getter.Get();

// Go method set entry for the promoted 'Getter.Set()' - selected through an interface embedded
// below a struct embed of outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static void Set<T>(this outer<T> recvᴛ, T v) => recvᴛ.Getter.Set(v);

partial struct pointers<T> {
    /*embed*/ internal ж<middle<T>> middle;
}

// Go method set entry for the promoted 'Getter.Get()' - selected through an interface embedded
// below a struct embed of pointers; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static T Get<T>(this pointers<T> recvᴛ) => recvᴛ.Getter.Get();

// Go method set entry for the promoted 'Getter.Set()' - selected through an interface embedded
// below a struct embed of pointers; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static void Set<T>(this pointers<T> recvᴛ, T v) => recvᴛ.Getter.Set(v);

partial struct swapped<K, V> {
    /*embed*/ internal middle<V> middle;
}

// Go method set entry for the promoted 'Getter.Get()' - selected through an interface embedded
// below a struct embed of swapped; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static V Get<K, V>(this swapped<K, V> recvᴛ) => recvᴛ.Getter.Get();

// Go method set entry for the promoted 'Getter.Set()' - selected through an interface embedded
// below a struct embed of swapped; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static void Set<K, V>(this swapped<K, V> recvᴛ, V v) => recvᴛ.Getter.Set(v);

partial struct @fixed {
    /*embed*/ internal middle<@string> middle;
}

partial struct partial<T> {
    /*embed*/ internal middle<T> middle;
}

// Go method set entry for the promoted 'Getter.Set()' - selected through an interface embedded
// below a struct embed of partial; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static void Set<T>(this partial<T> recvᴛ, T v) => recvᴛ.Getter.Set(v);

internal static T Get<T>(this partial<T> p) {
    T z = builtin.GoZero<T>();
    return z;
}

internal static partial T use<T>(Getter<T> g, T v) {
    g.Set(v);
    return g.Get();
}

internal static partial (T, @string) inside<T>(T v) {
    ref var o = ref heap<outer<T>>(new outer<T>(middle: new middle<T>(@base: new @base<T>(Getter: new cellжGetter<T>(Ꮡ(new cell<T>())), Namer: new tag("in")))), out var Ꮡo);
    Getter<T> g = o;
    g.Set(v);
    Namer n = new outerжNamer<T>(Ꮡo);
    return (o.Get(), n.Name());
}

internal static void main() { GoFrame ᒐ = default; try {
    ref var m = ref heap<middle<nint>>(new middle<nint>(@base: new @base<nint>(Getter: new cellжGetter<nint>(Ꮡ(new cell<nint>(1))), Namer: new tag("m"))), out var Ꮡm);
    ref var o = ref heap<outer<nint>>(new outer<nint>(middle: m), out var Ꮡo);
    fmt.Println(m.Get(), o.Get(), m.Name(), o.Name());
    o.Set(5);
    fmt.Println(m.Get(), o.Get(), use<nint>(o, 6), use<nint>(new outerжGetter<nint>(Ꮡo), 7), m.Get());
    var p = new pointers<nint>(Ꮡm);
    p.Set(8);
    fmt.Println(p.Get(), use<nint>(p, 9), o.Get(), p.Name());
    var s = new swapped<@string, nint>(m);
    fmt.Println(use<nint>(s, 10), s.Name());
    var f = new @fixed(new middle<@string>(@base: new @base<@string>(Getter: new cellжGetter<@string>(Ꮡ(new cell<@string>("a"))), Namer: new tag("f"))));
    fmt.Println(use<@string>(f, (@string)"b"), f.Name(), ((Getter<@string>)f).Get());
    var q = new partial<nint>(m);
    fmt.Println(use<nint>(q, 11), m.Get(), q.Name());
    var (ᴛ1, ᴛ2) = inside((@string)"x");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = inside(2.5D);
    fmt.Println(ᴛ3, ᴛ4);
    var get = o.middle.@base.Getter.Get;
    var set = ((Action<outer<nint>, nint>)((p0, p1) => p0.middle.@base.Getter.Set(p1)));
    set(o, 12);
    fmt.Println(get(), ((Func<outer<nint>, @string>)((p0) => p0.middle.@base.Namer.Name()))(o));
    var (_, isGetter) = ((any)o)._<Getter<nint>>(ᐧ);
    var (_, isOther) = ((any)o)._<Getter<@string>>(ᐧ);
    var (_, isNamer) = ((any)o)._<Namer>(ᐧ);
    fmt.Println(isGetter, isOther, isNamer);
    defer([GoFunc("main.func1")] () => {
        fmt.Println("recovered:", recover() != nil);
    }, ref ᒐ);
    outer<nint> zero = new(nil);
    zero.Get();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
