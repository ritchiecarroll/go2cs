namespace go;

using fmt = fmt_package;
using lib = ConstraintOfTwoParameters.lib_package;
using ConstraintOfTwoParameters;

partial class main_package {

partial interface Pairing<T, K> {
    T With(K _);
    K Get();
}

partial interface Chained<T, K> 
    /* where T : Chained[T, K] (not a C# clause: a pointer does not implement Chained[T, K]) */{
    T With(K _);
    K Get();
}

partial struct P {
    internal @string s;
}

public static ж<P> With(this ref P p, @string s) { return Ꮡ(new P(p.s + s)); }
public static @string Get(this ref P p) { return p.s; }

partial struct V {
    internal nint n;
}

public static V With(this V v, nint n) { return new V(v.n + n); }
public static nint Get(this V v) { return v.n; }

internal static partial T twice<T, K, TΔPairing>(T x, K k)
    where TΔPairing : struct, PairingΔshape<T, T, K>
{
    k = k.ΔCopy();

    return TΔPairing.With(TΔPairing.With(x, k), k);
}

internal static T chain<K, T, TΔChained>(T x, params variadic<K> ksʗp)
    where TΔChained : struct, ChainedΔshape<T, T, K>
{
    var ks = ksʗp.sslice();
    x = x.ΔCopy();

    foreach (var (_, k) in range(ks)) {
        x = TΔChained.With(x, k);
    }
    return x;
}

partial struct cell<T, K, TΔPairing>
    where TΔPairing : struct, PairingΔshape<T, T, K>
{
    internal T v;
    internal slice<T> past;
}

internal static partial T add<T, K, TΔPairing>(this ref cell<T, K, TΔPairing> c, K k)
    where TΔPairing : struct, PairingΔshape<T, T, K>
{
    k = k.ΔCopy();

    c.past = append(c.past, c.v.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref c.v, TΔPairing.With(c.v, k));
    return c.v.ΔCopy();
}

internal static partial void main() {
    var evalᴛ1 = twice<ж<P>, @string, PжPairingΔshape>(Ꮡ(new P("z")), (@string)"y");
    var evalᴛ2 = twice<V, nint, PairingΔshapeOf<V, V, nint>>(new V(1), 2);
    fmt.Println(evalᴛ1.s, evalᴛ2.n);
    var evalᴛ3 = chain<@string, ж<P>, PжChainedΔshape>(Ꮡ(new P("a")), (@string)"b", (@string)"c");
    var evalᴛ4 = chain<nint, V, ChainedΔshapeOf<V, V, nint>>(new V(1), 2, 3);
    fmt.Println(evalᴛ3.s, evalᴛ4);

    var start = Ꮡ(new P("q"));
    var c = new cell<ж<P>, @string, PжPairingΔshape>(v: start);
    var last = c.add((@string)"r");
    fmt.Println(last == c.v, c.past[0] == start, c.add((@string)"s").Get(), len(c.past));

    Pairing<ж<P>, @string> p = new PжPairing(start);
    fmt.Println(p.Get(), p.With((@string)"b").Get(), p.With((@string)"c").s);
    Chained<ж<P>, @string> w = new PжChained(start);
    fmt.Println(w.Get(), w.With((@string)"b").Get(), w.With((@string)"c").s, AreEqual(w, ((Chained<ж<P>, @string>)new PжChained(start))));
    Chained<V, nint> v = new V(4);
    fmt.Println(v.With(3).Get());
    any a = start.OrTypedNil();
    var (_, ok) = a._<Chained<ж<P>, @string>>(ᐧ);
    var (_, no) = a._<Chained<V, nint>>(ᐧ);
    fmt.Println(ok, no);

    lib.Log<ж<P>, @string, lib.PairingΔshapeDyn<ж<P>, ж<P>, @string>> log = default;
    var x = log.Add(start, (@string)"x");
    var evalᴛ5 = x == log.Last;
    var evalᴛ6 = log.Seen["qx"] == x;
    var evalᴛ7 = lib.Twice<ж<P>, @string, lib.PairingΔshapeDyn<ж<P>, ж<P>, @string>>(x, (@string)"!");
    var evalᴛ8 = lib.Twice<V, nint, lib.PairingΔshapeDyn<V, V, nint>>(new V(5), 1);
    fmt.Println(evalᴛ5, evalᴛ6, evalᴛ7.s, evalᴛ8.n);
    lib.Pairing<ж<P>, @string> l = new Pжlib_Pairing(x);
    fmt.Println(l.With((@string)"?").s);
    fmt.Printf("%T %T\n"u8, c, log);
}

} // end main_package
