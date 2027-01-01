namespace go.GenericHomePairs;

using fmt = fmt_package;
using sort = sort_package;

partial class lib_package {

partial interface Plain {
    @string Name();
}

partial interface Merger<E> {
    E Merge(E a, E b);
}

partial interface Lister<T> {
    nint Len();
    T At(nint i);
}

partial interface Both<T> :
    Lister<T>
{
    @string Name();
}

partial interface Keyed<K, V> {
    (K, V) Entry();
}

partial struct Node {
    public nint ID;
}

partial struct Add {
}

internal static nint Merge⁔(/*this*/ Add _, nint a, nint b) { return a + b; }

partial struct Pick {
}

internal static ж<Node> Merge⁔(/*this*/ Pick _, ж<Node> Ꮡa, ж<Node> Ꮡb) {
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    if (Ꮡa == nil || Ꮡb != nil && b.ID > a.ID) {
        return Ꮡb;
    }
    return Ꮡa;
}

partial struct Tag<K> {
    public K ΔK;
}

internal static @string Name⁔<K>(/*this*/ Tag<K> t) {
    t = t.ΔClone();

    return fmt.Sprint("tag ", (t.ΔK.ΔCopy()).OrTypedNilOf());
}

partial struct Last<E> {
}

internal static E Merge⁔<E>(/*this*/ Last<E> _, E a, E b) {
    b = b.ΔCopy();

    return b;
}

partial struct Flip<E, L, LΔMerger>
    where LΔMerger : struct, MergerΔshape<L, E>
{
    internal L l;
}

internal static partial E Merge⁔<E, L, LΔMerger>(/*this*/ Flip<E, L, LΔMerger> f, E a, E b)
    where LΔMerger : struct, MergerΔshape<L, E>
{ return LΔMerger.Merge(f.l, b, a); }

partial struct Maps<K, V> {
}

internal static map<K, V> Merge⁔<K, V>(/*this*/ Maps<K, V> _, map<K, V> a, map<K, V> b) {
    var @out = new map<K, V>{};
    foreach (var (_, m) in range(slice<map<K, V>>([a, b]))) {
        foreach (var (kᴛ1, v) in m) {
            var k = kᴛ1.ΔCopy();

            @out[k] = v.ΔCopy();
        }
    }
    return @out;
}

partial struct Pair<V, K> {
    public V ΔV;
    public K ΔK;
}

internal static (K, V) Entry⁔<V, K>(/*this*/ Pair<V, K> p) { return (p.ΔK.ΔCopy(), p.ΔV.ΔCopy()); }

partial struct Seq<T> /*[]T*/;

internal static nint Len⁔<T>(/*this*/ Seq<T> s) { return len(s); }

internal static T At⁔<T>(/*this*/ Seq<T> s, nint i) { return s[i].ΔCopy(); }

internal static @string Name⁔<T>(/*this*/ Seq<T> s) { return "seq"; }

partial struct Words /*[]@string*/;

internal static nint Len⁔(/*this*/ Words w) { return len(w); }

internal static @string At⁔(/*this*/ Words w, nint i) { return w[i]; }

partial struct Named<T> {
    /*embed*/ public Seq<T> Seq;
    public @string Title;
}

partial struct Counter {
    public nint N;
}

internal static @string Name⁔(/*this*/ ref Counter c) { return fmt.Sprint("counter ", c.N); }

public static partial E /*e*/ Reduce<L, E, LΔMerger>(params variadic<E> esʗp)
    where LΔMerger : struct, MergerΔshape<L, E>
{
    E e = builtin.GoZero<E>();
    var es = esʗp.sslice();

    L l = builtin.GoZero<L>();
    foreach (var (_, x) in range(es)) {
        e = LΔMerger.Merge(l, e, x);
    }
    return e;
}

public static partial @string Call<T>(T t)
    where T : Plain
{ return t.Name(); }

public static partial slice<T> /*out*/ All<S, T>(S s)
    where S : Lister<T>
{
    slice<T> @out = default;
    s = s.ΔCopy();

    foreach (var i in range(s.Len())) {
        @out = append(@out, s.At(i));
    }
    return @out;
}

public static partial @string Title<S, T>(S s)
    where S : Both<T>
{
    s = s.ΔCopy();

    return fmt.Sprint(s.Name(), s.Len());
}

public static partial @string Index<E, K, V, EΔKeyed>(params variadic<E> esʗp)
    where EΔKeyed : struct, KeyedΔshape<E, K, V>
{
    var es = esʗp.sslice();

    var m = new map<K, V>{};
    foreach (var (_, e) in range(es)) {
        var (k, v) = EΔKeyed.Entry(e);
        m[k] = v.ΔCopy();
    }
    slice<@string> lines = default;
    foreach (var (kᴛ1, vᴛ1) in m) {
        var k = kᴛ1.ΔCopy();
        var v = vᴛ1.ΔCopy();

        lines = append(lines, fmt.Sprint((k).OrTypedNilOf(), "=", (v).OrTypedNilOf()));
    }
    sort.Strings(lines);
    return fmt.Sprint(lines);
}

} // end lib_package
