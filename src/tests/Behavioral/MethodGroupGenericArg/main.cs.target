namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint addInt(nint a, nint b) { return a + b; }

internal static E foldSlice<S, E>(S s, Func<E, E, E> combine)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    E acc = builtin.GoZero<E>();
    foreach (var (_, v) in range(s)) {
        acc = combine(acc, v);
    }
    return acc;
}

internal static bool equalPair<T>(T a, T b) { return AreEqual(a, b); }

internal static bool pairEqual<S1, S2, E1, E2>(S1 s1, S2 s2, Func<E1, E2, bool> eq)
    where S1 : /* ~[]E1 */ ISlice<E1>, ISupportMake<S1>, ISliceWrap<S1, E1>, new()
    where S2 : /* ~[]E2 */ ISlice<E2>, ISupportMake<S2>, ISliceWrap<S2, E2>, new()
{
    if (len(s1) != len(s2)) {
        return false;
    }

    foreach (var i in range(len(s1))) {
        if (!eq(s1[i], s2[i])) {
            return false;
        }
    }

    return true;
}

internal static S insertAt<S, E>(S s, nint i, params variadic<E> vʗp)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var v = vʗp.sslice();

    var @out = make<S>(0, len(s) + len(v));
    @out = appendꓸꓸꓸ<S, E>(@out, builtin.subslice<S, E>(s, 0, i));
    @out = appendꓸꓸꓸ<S, E>(@out, v);
    @out = appendꓸꓸꓸ<S, E>(@out, builtin.subslice<S, E>(s, i));

    return @out;
}

internal static void reverse<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    for ((nint i, nint j) = (0, len(s) - 1); i < j; (i, j) = (i + 1, j - 1)) {
        global::go.golib.GoValueAssign.Swap(ref s[i], ref s[j]);
    }
}

internal static partial void applyTo<S>(S v, Action<S> f) { f(v); }

partial struct namedInts /*[]nint*/;

internal static bool sliceEq<S, E>(S a, S b)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    if (len(a) != len(b)) {
        return false;
    }

    foreach (var i in range(len(a))) {
        if (!AreEqual(a[i], b[i])) {
            return false;
        }
    }

    return true;
}

partial struct row /*[]nint*/;

internal static bool rowsEqual(slice<row> a, slice<row> b) {
    return pairEqual<slice<row>, slice<row>, row, row>(a, b, sliceEq<row, nint>);
}

internal static void main() {
    var nums = slice<nint>([1, 2, 3, 4]);
    nint sum = foldSlice<slice<nint>, nint>(nums, addInt);
    fmt.Println(sum);

    fmt.Println(pairEqual<slice<nint>, slice<nint>, nint, nint>(nums, slice<nint>([1, 2, 3, 4]), equalPair<nint>));
    fmt.Println(pairEqual<slice<nint>, slice<nint>, nint, nint>(nums, slice<nint>([1, 2, 9, 4]), equalPair<nint>));

    fmt.Println(insertAt<slice<nint>, nint>(nums, 1));
    fmt.Println(insertAt(nums, 1, (nint)7, (nint)8));

    var plain = slice<nint>([1, 2, 3]);
    applyTo<slice<nint>>(plain, reverse<slice<nint>, nint>);
    fmt.Println(plain);

    var named = new namedInts(new nint[]{4, 5, 6}.slice());
    applyTo<namedInts>(named, reverse<namedInts, nint>);
    fmt.Println(named);

    fmt.Println(rowsEqual([slice<nint>([1, 2]), slice<nint>([3])], [slice<nint>([1, 2]), slice<nint>([3])]));
    fmt.Println(rowsEqual([slice<nint>([1, 2]), slice<nint>([3])], [slice<nint>([1, 2]), slice<nint>([4])]));
}

} // end main_package
