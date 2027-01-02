namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface source<ΔT> {
    ΔT T();
}

partial interface store<ΔK, ΔV> {
    slice<ΔK> K();
    (ΔV, error) V(ΔK key, params variadic<ΔV> moreʗp);
    map<ΔK, ΔV> all(Func<ΔK, ΔV, bool> _);
}

partial interface named<ΔT> :
    source<ΔT>
{
    @string name();
}

partial interface shower<ΔT> 
    where ΔT : fmt.Stringer{
    @string T(ΔT _);
}

partial struct cell<T> {
    internal T v;
}

internal static T T<T>(this cell<T> c) { return c.v.ΔCopy(); }

internal static @string name<T>(this cell<T> c) {
    c = c.ΔClone();

    return fmt.Sprint("cell ", (c.v.ΔCopy()).OrTypedNilOf());
}

partial struct slot<T> {
    internal T v;
}

internal static T T<T>(this ref slot<T> s) { return s.v.ΔCopy(); }

partial struct table<K, V> {
    internal slice<K> keys;
    internal map<K, V> values;
}

internal static slice<K> K<K, V>(this ref table<K, V> t) { return t.keys; }

internal static (V, error) V<K, V>(this ref table<K, V> t, K key, params variadic<V> moreʗp) {
    var more = moreʗp.sslice();
    key = key.ΔCopy();

    var (v, ok) = t.values[key, ꟷ].ΔCopy(); if (ok) {
        return (v, default);
    }
    if (len(more) > 0) {
        return (more[0].ΔCopy(), default);
    }
    V zero = builtin.GoZero<V>();
    return (zero, fmt.Errorf("no %v"u8, (key).OrTypedNilOf()));
}

internal static partial map<K, V> all<K, V>(this ref table<K, V> t, Func<K, V, bool> yield) {
    foreach (var (_, k) in range(t.keys)) {
        if (!yield(k, t.values[k, builtin.GoZero<V>])) {
            break;
        }
    }
    return t.values;
}

partial struct number /*num:nint*/;

internal static @string String(this number n) { return fmt.Sprint("number ", (nint)n); }

partial struct asText {
}

internal static @string T(this asText _, number n) { return n.String(); }

internal static partial T read<T>(source<T> s) { return s.T(); }

internal static partial T readAs<T, S>(S s)
    where S : source<T>
{ return s.T(); }

partial interface counted {
    nint T();
}

partial struct size /*num:nint*/;

internal static nint T(this size s) { return (nint)s; }

partial struct stack<T> {
    internal slice<T> all;
}

internal static nint T<T>(this ref stack<T> s) { return len(s.all); }

internal static partial nint /*n*/ count<T, TΔcounted>(params variadic<T> allʗp)
    where TΔcounted : struct, countedΔshape<T>
{
    nint n = default;
    var all = allʗp.sslice();

    foreach (var (_, one) in range(all)) {
        n += TΔcounted.T(one);
    }
    return n;
}

internal partial interface isSource_type<ΔT> /*dyn*/ {
    ΔT T();
}

internal static bool isSource<T>(any x) {
    var (_, ok) = x._<isSource_type<T>>(ᐧ);
    return ok;
}

internal static partial nint /*n*/ sumKeys<K, V>(store<K, V> s) {
    nint n = default;

    s.all([GoFunc("sumKeys[...].func1")] (K _Δp0, V _Δp1) => {
        n++;
        return true;
    });
    var evalᴛ1 = s.K();
    return n = n + len(evalᴛ1);
}

partial struct holder<T> {
    /*embed*/ internal source<T> source;
}

// Go method set entry for the promoted 'source.T()' - provided ONLY by the embedded
// interface field in *holder's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static T T<T>(this holder<T> recvᴛ) => recvᴛ.source.T();

partial interface setter<ΔT> {
    //  Type constraints: *T
    // Derived operators: none
    void T(ΔT _);
}

partial interface setGetter<ΔT> {
    //  Type constraints: *T
    // Derived operators: none
    void T(ΔT _);
    ΔT W();
}

partial struct word {
    internal @string s;
}

internal static void T(this ref word w, word v) { w.s += v.s; }
internal static word W(this ref word w) { return w; }

internal static partial void setOne<T, PΔsetter>(ж<T> to, T v)
    /* where P : setter[T] (erased: P renders as ж<T>) */
    where PΔsetter : struct, setterΔshape<ж<T>, T>
{ PΔsetter.T(to, v); }

internal static partial T setAll<T, PΔsetGetter>(params variadic<T> vsʗp)
    /* where P : setGetter[T] (erased: P renders as ж<T>) */
    where PΔsetGetter : struct, setGetterΔshape<ж<T>, T>
{
    var vs = vsʗp.sslice();

    ref var all = ref heap(builtin.GoZero<T>(), out var Ꮡall);
    foreach (var (_, v) in range(vs)) {
        setOne<T, setterΔshapeViasetGetter<ж<T>, T, PΔsetGetter>>(Ꮡall, v);
    }
    return PΔsetGetter.W(Ꮡall);
}

internal static partial void main() { GoFrame ᒐ = default; try {
    var (c, p) = (new cell<nint>(7), Ꮡ(new slot<@string>("a")));
    fmt.Println(c.T(), p.T(), read<nint>(c), read<@string>(new slotжsource<@string>(p)), readAs<nint, cell<nint>>(c), readAs<@string, slotжsourceᴾ<@string>>(p));

    named<nint> n = c;
    source<nint> wide = n;
    fmt.Println(n.T(), n.name(), wide.T());

    store<@string, nint> s = new tableжstore<@string, nint>(Ꮡ(new table<@string, nint>(["x", "y"], new map<@string, nint>{["x"] = 1, ["y"] = 2})));
    var (v, err) = s.V((@string)"x");
    var (w, werr) = s.V((@string)"z");
    var (d, derr) = s.V((@string)"z", 5);
    fmt.Println(s.K(), v, err, w, werr, d, derr, sumKeys(s));

    shower<number> show = new asText();
    fmt.Println(show.T(3), count<size, countedΔshapeOf<size>>((size)7, (size)8), count<ж<stack<@string>>, stackжcountedΔshape<@string>>(Ꮡ(new stack<@string>(["a", "b"]))));

    fmt.Println(setAll<word, wordжsetGetterΔshape>(new word("a"), new word("b")));

    any x = c;
    var (r, ok) = x._<source<nint>>(ᐧ);
    var (_, other) = x._<source<@string>>(ᐧ);
    fmt.Println(r.T(), ok, other, isSource<nint>(x), isSource<@string>(p.OrTypedNil()), isSource<nint>(p.OrTypedNil()));

    var h = new holder<nint>(c);
    var f = h.source.T;
    var g = ((Func<source<nint>, nint>)([GoWrapper("source[...].T")] (p0) => builtin.wrapperRecv(p0).T()));
    fmt.Println(h.source.T(), f(), g(h), fmt.Sprintf("%T %T"u8, h, x));

    defer([GoFunc("main.func1")] () => {
        fmt.Println("nil", recover() != nil);
    }, ref ᒐ);
    source<nint> none = default;
    none.T();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
