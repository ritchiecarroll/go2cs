namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair /*[2]nint*/;

partial struct trio /*[3]nint*/;

internal static slice<nint> tail<T>(T a)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    a = a.ΔCopy();

    var s = a[1..];
    s[0] += 10;
    return slice<nint>([a[0], a[1], len(s), cap(s)]);
}

internal static slice<nint> whole<T>(T a)
    where T : /* ~[3]int */ IArray<nint>, new()
{
    a = a.ΔCopy();

    var s = a[..];
    s[2] = 7;
    return slice<nint>([a[2], len(s), cap(s)]);
}

internal static slice<nint> window<T>(T a)
    where T : /* ~[3]int */ IArray<nint>, new()
{
    a = a.ΔCopy();

    var s = a[1..2];
    var f = a.slice(0, 1, 2);
    s[0] = 40;
    f = append(f, (nint)50);
    return slice<nint>([a[0], a[1], a[2], len(s), cap(s), len(f), cap(f)]);
}

internal static T fill<T, Tᴀ>()
    where T : /* ~[3]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    T x = GoArrayZero.Of<T, Tᴀ>();
    var s = x[..];
    foreach (var i in range(len(s))) {
        s[i] = i + 1;
    }
    return x.ΔCopy();
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }

internal static slice<nint> span<T>(T a, nint lo, nint hi)
    where T : /* ~[3]int */ IArray<nint>, new()
{
    a = a.ΔCopy();

    var s = a.slice(lo, hi);
    s[0] = 60;
    var t = a.slice(lo);
    return slice<nint>([a[lo], len(s), cap(s), len(t)]);
}

internal static S clip<S>(S s)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    var t = builtin.subslice3<S, nint>(s, 0, 1, 2);
    t = append(t, (nint)70);
    return s;
}

internal static S grow<S>(S s)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    UntypedInt k = 4;
    return append(s, (nint)(1 << 3), (nint)(k + 1), (nint)(2), (nint)(-k));
}

internal static S words<S>(S s)
    where S : /* ~[]string */ ISlice<@string>, ISupportMake<S>, ISliceWrap<S, @string>, new()
{ return append(s, (@string)("p"u8), (@string)("q")); }

internal static void main() {
    var p = new pair(new nint[]{1, 2}.array());
    fmt.Println("tail pair:", tail(p), p.Clone());
    var q = array<nint>([3, 4]);
    fmt.Println("tail [2]int:", tail(q), q.Clone());

    var t = new trio(new nint[]{1, 2, 3}.array());
    fmt.Println("whole trio:", whole(t), t.Clone());
    fmt.Println("window trio:", window(t), t.Clone());
    fmt.Println("window [3]int:", window(array<nint>([5, 6, 7])));

    fmt.Println("span trio:", span(t, 1, 3), t.Clone());
    fmt.Println("span [3]int:", span(array<nint>([1, 2, 3]), 1, 3));
    fmt.Println("clip []int:", clip(slice<nint>([1, 2, 3])));
    fmt.Println("grow []int:", grow(slice<nint>([0])));
    fmt.Println("words []string:", words(slice<@string>(["a"])));

    fmt.Println("fill trio:", fill<trio, ᴀnone>());
    fmt.Println("fill [3]int:", fill<array<nint>, ᴀ3>());
}

} // end main_package
