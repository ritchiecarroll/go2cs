namespace go;

using fmt = fmt_package;

partial class main_package {

public delegate T Pipe<T>(T _);

public static partial T Run<T>(this Pipe<T> p, T v) { return p(p(v)); }

public static void Set<T>(this ж<Pipe<T>> Ꮡp, Func<T, T> f) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = (f is {} fnᴛ1 ? new Pipe<T>(fnᴛ1) : null);
}

public static partial E /*once*/ Once<E>(this Pipe<E> p, E v) { return p(v); }

partial interface runner<T> {
    T Run(T _);
}

partial interface setter<T> :
    runner<T>
{
    void Set(Func<T, T> _);
}

partial interface oncer<T> {
    T Once(T _);
}

partial struct holder<T> {
    /*embed*/ public Pipe<T> Pipe;
}

partial struct deep<T> {
    /*embed*/ internal holder<T> holder;
    internal nint n;
}

partial struct keyed<K, V> {
    /*embed*/ public Pipe<V> Pipe;
    internal K key;
}

partial struct byPointer<T> {
    /*embed*/ public ж<Pipe<T>> Pipe;
}

partial struct cell<T> {
    internal T v;
}

internal static E Once<E>(this cell<E> c, E v) { return c.v.ΔCopy(); }

internal static ж<E> Put<E>(this ж<cell<E>> Ꮡc, E v) {
    ref var c = ref Ꮡc.DerefOrNull();

    global::go.golib.GoValueAssign.CopyInto(ref c.v, v);
    return Ꮡc.Ꮡv;
}

partial struct pair<K, V> {
    internal K key;
    internal V val;
}

internal static (K, V) Flip<V, K>(this pair<V, K> p) { return (p.val.ΔCopy(), p.key.ΔCopy()); }

partial interface putter<T> :
    oncer<T>
{
    ж<T> Put(T _);
}

partial interface flipper<A, B> {
    (A, B) Flip();
}

partial struct cellHolder<K, V> {
    /*embed*/ internal cell<V> cell;
    internal K key;
}

partial struct cellPointer<T> {
    /*embed*/ internal ж<cell<T>> cell;
}

partial struct pairHolder<X, Y> {
    /*embed*/ internal pair<Y, X> pair;
}

internal static partial T through<T>(runner<T> r, T v) { return r.Run(v); }

internal static runner<T> wrap<T>(Func<T, T> f) { return new holder<T>((f is {} fnᴛ1 ? new Pipe<T>(fnᴛ1) : null)); }

internal static void generics() {
    ref var inc = ref heap<Pipe<nint>>(new Pipe<nint>([GoFunc("generics.func1")] (nint n) => n + 1), out var Ꮡinc);
    var dup = new Pipe<@string>([GoFunc("generics.func2")] (@string sΔ1) => sΔ1 + sΔ1);

    fmt.Println(through<nint>(new holder<nint>(inc), 7), through<@string>(new holder<@string>(dup), (@string)"a"));
    fmt.Println(through<nint>(new deep<nint>(new holder<nint>(inc), 1), 7), through<nint>(new deepжrunner<nint>(Ꮡ(new deep<nint>(new holder<nint>(inc), 1))), 8));
    fmt.Println(through<nint>(new keyed<@string, nint>(inc, "k"), 1), through<@string>(new keyed<@string, @string>(dup, "k"), (@string)"b"));
    fmt.Println(through<nint>(new byPointer<nint>(Ꮡinc), 2));
    fmt.Println(wrap<nint>([GoFunc("generics.func3")] nint (nint n) => n * 3).Run(2), wrap<@string>([GoFunc("generics.func4")] @string (@string sΔ2) => "<"u8 + sΔ2 + ">"u8).Run((@string)"w"));

    oncer<@string> o = new keyedжoncer<nint, @string>(Ꮡ(new keyed<nint, @string>(dup, 1)));
    fmt.Println(o.Once((@string)"c"), new keyed<@string, nint>(inc, "k").Once(1));

    var h = Ꮡ(new holder<nint>(inc));
    setter<nint> s = new holderжsetter<nint>(h);
    s.Set([GoFunc("generics.func5")] (nint n) => n * 10);
    fmt.Println(s.Run(4), h.Run(5));

    any v = new holder<@string>(dup);
    var (r, ok) = v._<runner<@string>>(ᐧ);
    var (_, no) = v._<runner<nint>>(ᐧ);
    fmt.Println(ok, no, r.Run((@string)"z"));

    var ch = Ꮡ(new cellHolder<@string, nint>(new cell<nint>(5), "k"));
    putter<nint> p = new cellHolderжputter<@string, nint>(ch);
    p.Put(6).Value++;
    var evalᴛ1 = p.Once(1);
    var evalᴛ2 = ((oncer<nint>)ch.Value).Once(0);
    fmt.Println(evalᴛ1, ch.v, evalᴛ2);

    putter<@string> q = new cellPointer<@string>(Ꮡ(new cell<@string>("x")));
    q.Put((@string)"y").Value += "z"u8;
    fmt.Println(q.Once(""u8));

    flipper<nint, @string> f = new pairHolder<nint, @string>(new pair<@string, nint>("n", 2));
    var (ᴛ1, ᴛ2) = f.Flip();
    fmt.Println(ᴛ1, ᴛ2);
}

} // end main_package
