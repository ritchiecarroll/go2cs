namespace go;

using cmp = cmp_package;
using fmt = fmt_package;

partial class main_package {

partial interface sizer {
    nint Len();
}

partial struct rack<T, TΔsizer>
    where TΔsizer : struct, sizerΔshape<T>
{
    internal slice<T> items;
}

internal static partial nint total<T, TΔsizer>(this ref rack<T, TΔsizer> r)
    where TΔsizer : struct, sizerΔshape<T>
{
    nint n = 0;

    foreach (var (_, item) in range(r.items)) {
        n += TΔsizer.Len(item);
    }

    return n;
}

partial struct box<T> {
    internal slice<T> vals;
}

internal static nint Len<T>(this ref box<T> b) { return len(b.vals); }

partial struct sorted<T>
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal slice<T> vals;
}

internal static nint Len<T>(this ref sorted<T> s)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return len(s.vals); }

partial struct named<T>
    where T : fmt.Stringer
{
    internal T val;
}

internal static partial nint Len<T>(this ref named<T> n)
    where T : fmt.Stringer
{ return len(n.val.String()); }

partial interface sizedOf_T /*dyn*/ {
    nint Size();
}

partial struct sizedOf<T>
    where T : sizedOf_T
{
    internal T val;
}

internal static partial nint Len<T>(this ref sizedOf<T> s)
    where T : sizedOf_T
{ return s.val.Size(); }

partial struct city {
    internal @string name;
}

internal static @string String(this city c) { return c.name; }
internal static nint Size(this city c) { return len(c.name) * 2; }

partial interface store<K, V> {
    V Get(K _);
    void Put(K _Δp0, V _Δp1);
}

partial struct cache<V> {
    internal map<@string, V> m;
}

internal static V Get<V>(this ref cache<V> c, @string k) { return c.m[k, builtin.GoZero<V>].ΔCopy(); }
internal static void Put<V>(this ref cache<V> c, @string k, V v) { c.m[k] = v.ΔCopy(); }

partial struct layered<K, V, S, SΔstore>
    where SΔstore : struct, storeΔshape<S, K, V>
{
    internal S upper, lower;
}

internal static partial V move<K, V, S, SΔstore>(this ref layered<K, V, S, SΔstore> l, K k)
    where SΔstore : struct, storeΔshape<S, K, V>
{
    k = k.ΔCopy();

    var v = SΔstore.Get(l.lower, k);
    SΔstore.Put(l.upper, k, v);

    return SΔstore.Get(l.upper, k);
}

internal static ж<rack<ж<box<T>>, boxжsizerΔshape<T>>> rackOf<T>(params variadic<T> valsʗp) {
    var vals = valsʗp.slice();

    return Ꮡ(new rack<ж<box<T>>, boxжsizerΔshape<T>>(items: [Ꮡ(new box<T>(vals: vals)), Ꮡ(new box<T>(vals: vals))]));
}

partial interface setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

partial struct @ref<V> {
    internal @string name;
    internal V val;
}

internal static void Set<V>(this ref @ref<V> r, @string s) { r.name = s; }

partial struct filler<T, PΔsetter>
    /* where P : setter[T] (erased: P renders as ж<T>) */
    where PΔsetter : struct, setterΔshape<ж<T>, T>
{
    internal slice<T> @out;
}

internal static partial void add<T, PΔsetter>(this ref filler<T, PΔsetter> f, @string s)
    /* where P : setter[T] (erased: P renders as ж<T>) */
    where PΔsetter : struct, setterΔshape<ж<T>, T>
{
    ref var t = ref heap(builtin.GoZero<T>(), out var Ꮡt);
    PΔsetter.Set(Ꮡt, s);
    f.@out = append(f.@out, t.ΔCopy());
}

internal static void genericElements() {
    var a = Ꮡ(new rack<ж<box<nint>>, boxжsizerΔshape<nint>>(items: [Ꮡ(new box<nint>(vals: slice<nint>([1, 2, 3]))), Ꮡ(new box<nint>(vals: slice<nint>([4])))]));
    var b = new rack<ж<box<@string>>, boxжsizerΔshape<@string>>(items: [Ꮡ(new box<@string>(vals: slice<@string>(["x"])))]);
    fmt.Println(a.total(), b.total(), rackOf((@string)"p", (@string)"q").total());

    var c = new rack<ж<sorted<float64>>, sortedжsizerΔshape<float64>>(items: [Ꮡ(new sorted<float64>(vals: slice<float64>([1D, 2D])))]);
    var d = new rack<ж<named<city>>, namedжsizerΔshape<city>>(items: [Ꮡ(new named<city>(val: new city("Rome")))]);
    var e = new rack<ж<sizedOf<city>>, sizedOfжsizerΔshape<city>>(items: [Ꮡ(new sizedOf<city>(val: new city("Oslo")))]);
    fmt.Println(c.total(), d.total(), e.total());

    var (up, low) = (Ꮡ(new cache<nint>(m: new map<@string, nint>{})), Ꮡ(new cache<nint>(m: new map<@string, nint>{["k"] = 7})));
    var l = new layered<@string, nint, ж<cache<nint>>, cacheжstoreΔshape<nint>>(upper: up, lower: low);
    fmt.Println(l.move((@string)"k"), up.m);

    var f = Ꮡ(new filler<@ref<nint>, @refжsetterΔshape<nint>>());
    f.add("one");
    f.add("two");
    fmt.Println(f.@out);
    fmt.Printf("%T %T\n"u8, a.OrTypedNil(), c);
}

} // end main_package
