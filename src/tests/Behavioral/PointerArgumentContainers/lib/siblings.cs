namespace go.PointerArgumentContainers;

using sort = sort_package;
using System.Runtime.CompilerServices;

partial class lib_package {

partial struct List<T> /*[]T*/;

public static partial S First<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, NamedΔshape<E>
{
    _ = EΔNamed.Name(s[0]);
    return builtin.subslice<S, E>(s, 0, 1);
}

public static partial slice<@string> /*r*/ Names<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, NamedΔshape<E>
{
    slice<@string> r = default;

    foreach (var (_, x) in range(s)) {
        r = append(r, EΔNamed.Name(x));
    }
    return r;
}
public static partial slice<@string> /*r*/ Keys<M, K, V, VΔNamed>(M m)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
    where VΔNamed : struct, NamedΔshape<V>
{
    slice<@string> r = default;

    foreach (var (_, x) in m) {
        r = append(r, VΔNamed.Name(x));
    }
    sort.Strings(r);
    return r;
}
public static S SortBy<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, NamedΔshape<E>
{
    sort.Slice(s, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("SortBy[...].func1")] (nint i, nint j) => EΔNamed.Name(s[i]) < EΔNamed.Name(s[j]));
    return s;
}

public static partial any Boxed<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, NamedΔshape<E>
{
    _ = EΔNamed.Name(s[0]);
    return s;
}

public static partial void Set<S, E, EΔNamed>(S s, E x)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, NamedΔshape<E>
{
    x = x.ΔCopy();

    assign(ref s[0], x);
    _ = EΔNamed.Name(x);
}

public static partial @string Call<F, E, EΔNamed>(F f, E x)
    where F : /* ~func(E) string */ global::System.Delegate
    where EΔNamed : struct, NamedΔshape<E>
{
    x = x.ΔCopy();

    return global::go.golib.GoFuncConversion.As<Func<E, @string>>(f)(x) + EΔNamed.Name(x);
}

public static partial @string Two<S, D, E, EΔNamed>(D d)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where D : /* ~[]S */ ISlice<S>, ISupportMake<D>, ISliceWrap<D, S>, new()
    where EΔNamed : struct, NamedΔshape<E>
{ return EΔNamed.Name(d[0][0]); }
public static partial @string /*r*/ Join<T, TΔNamed>(slice<T> xs)
    where TΔNamed : struct, NamedΔshape<T>
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += TΔNamed.Name(x);
    }
    return r;
}

partial interface Lesser<T> {
    bool Less(T _);
}

public partial interface Min_E<E> /*dyn*/ {
    bool Less(E _);
}

public static partial E Min<S, E, EΔMin_E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔMin_E : struct, Min_EΔshape<E, E>
{
    var m = s[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(builtin.subslice<S, E>(s, 1))) {
        var x = vᴛ1.ΔCopy();

        if (EΔMin_E.Less(x, m)) {
            m = x;
        }
    }
    return m;
}
public static partial S Sort<S, E, EΔLesser>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔLesser : struct, LesserΔshape<E, E>
{
    foreach (var i in range(len(s))) {
        for (nint j = i; j > 0 && EΔLesser.Less(s[j], s[j - 1]); j--) {
            swap(ref s[j], ref s[j - 1]);
        }
    }
    return s;
}

partial interface SliceOf<E> {
    //  Type constraints: ~[]E
    // Derived operators: none
}

public static partial S Kept<S, E, EΔNamed>(S s)
    where S : /* SliceOf[E] */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, NamedΔshape<E>
{
    _ = EΔNamed.Name(s[0]);
    return s;
}

} // end lib_package
