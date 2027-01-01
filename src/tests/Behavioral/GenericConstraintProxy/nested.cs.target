namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface into<K> {
    K Into(K _);
}

partial struct many /*[]nint*/;

internal static slice<nint> Into(this many m, slice<nint> k) { return appendꓸꓸꓸ(k, m); }

internal static partial slice<K> nested<K, T>(T v, slice<K> k)
    where T : into<slice<K>>
{ return v.Into(k); }

partial struct word /*@string*/;

internal static word Merge(this word w, slice<word> all) {
    foreach (var (_, x) in range(all)) {
        w += x;
    }

    return w;
}

partial interface merger<T> {
    T Merge(slice<T> _);
}

partial interface folder<M> {
    nint Fold(map<@string, M> _);
}

partial struct tally /*num:nint*/;

internal static nint Fold(this tally t, map<@string, tally> m) {
    nint n = (nint)t;

    foreach (var (_, v) in m) {
        n += (nint)v;
    }

    return n;
}

internal static partial T merge<T>(T first, params variadic<T> restʗp)
    where T : merger<T>
{
    var rest = restʗp.slice();

    return first.Merge(rest);
}

internal static partial nint fold<T>(T v)
    where T : folder<T>
{ return v.Fold(new map<@string, T>{["a"] = v.ΔCopy(), ["b"] = v}); }

partial interface listed<E> {
    slice<E> Each();
}

partial struct ints {
    internal nint n;
}

internal static slice<slice<nint>> Each(this ints i) { return [[i.n], [i.n + 1]]; }

internal static partial slice<E> /*out*/ flat<E, L>(L l)
    where L : listed<slice<E>>
{
    slice<E> @out = default;

    foreach (var (_, part) in range(l.Each())) {
        @out = appendꓸꓸꓸ(@out, part);
    }

    return @out;
}

partial struct crate {
    internal nint n;
}

internal static nint Into(this ref crate b, nint k) { return b.n + k; }
internal static slice<slice<@string>> Each(this ref crate b) { return [["b"], ["c"]]; }

internal static partial K ptr<K, T>(T v, K k)
    where T : into<K>
{ return v.Into(k); }

partial struct holder<E, L, LΔlisted>
    where LΔlisted : struct, listedΔshape<L, slice<E>>
{
    internal L l;
}

internal static partial E first<E, L, LΔlisted>(this holder<E, L, LΔlisted> h)
    where LΔlisted : struct, listedΔshape<L, slice<E>>
{ return LΔlisted.Each(h.l)[0][0].ΔCopy(); }

internal static void nestedArguments() {
    fmt.Println(nested(new many(new nint[]{2}.slice()), slice<nint>([1])), merge((word)(@string)"a", (word)((@string)"b"), (word)((@string)"c")), fold((tally)4));
    fmt.Println(flat<nint, ints>(new ints(5)), flat<@string, crateжlistedᴾ>(Ꮡ(new crate(1))), ptr<nint, crateжintoᴾ>(Ꮡ(new crate(7)), 1));
    fmt.Println(new holder<nint, ints, listedΔshapeOf<ints, slice<nint>>>(new ints(3)).first(), new holder<@string, ж<crate>, crateжlistedΔshape>(Ꮡ(new crate(3))).first());
}

} // end main_package
