global using anyWide = object;

namespace go;

using fmt = fmt_package;
using slices = slices_package;

partial class main_package {

internal static T laterOf<T>(T a, T b) {
    b = b.ΔCopy();

    return b;
}

internal static T only<T>(T b) {
    b = b.ΔCopy();

    return b;
}

internal static T lastOf<T>(params variadic<T> bʗp) {
    var b = bʗp.sslice();

    return b[len(b) - 1].ΔCopy();
}

internal static (K, V) pairOf<K, V>(K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    return (k, v);
}

partial struct anyInt /*num:nint*/;

internal static UntypedInt anyThree => 3;
internal static UntypedFloat anyHalf => 2.5;

internal static void showBoxed(any v) { fmt.Printf("%T %v\n"u8, v, v); }

internal static void beside() {
    besideMore();
    showBoxed(laterOf((any)(nint)1, (any)((nint)(1 + 2))));
    showBoxed(laterOf((any)(nint)1, (any)((nint)3)));
    showBoxed(laterOf<any>((any)(nint)1, (any)((nint)(anyThree))));
    showBoxed(laterOf<any>((any)(nint)1, (any)((nint)(anyThree + 1))));
    showBoxed(laterOf<any>((any)(nint)1, (any)((nint)(-anyThree))));
    showBoxed(laterOf((any)(nint)1, (any)((nint)(-(1 + 2)))));
    showBoxed(laterOf((any)(nint)1, (any)((nint)(1 + 2))));
    showBoxed(laterOf((any)(nint)1, (any)(1.5D * 2D)));
    showBoxed(laterOf((any)(nint)1, (any)((nint)(7 / 2))));
    showBoxed(laterOf((any)(nint)1, (any)((rune)'a' + 1)));
    showBoxed(laterOf((any)(nint)1, (any)((nint)(1 << 3))));
    showBoxed(laterOf((any)(nint)1, (any)((@string)("a" + "b"))));
    showBoxed(laterOf((any)(nint)1, (any)((@string)"a")));
    showBoxed(laterOf((any)(nint)1, (any)(1 < 2)));
    showBoxed(laterOf((any)(nint)1, (any)(true)));
    showBoxed(laterOf<any>((any)(nint)1, (any)((float64)(anyHalf * 2D))));
    showBoxed(laterOf((any)(nint)1, (any)(2D.i())));
    showBoxed(laterOf<any>((nint)1, (nint)(1 + 2)));
    showBoxed(laterOf((any)((nint)(1 + 2)), (any)(nint)1));
    showBoxed(only<any>((nint)(1 + 2)));
    showBoxed(only<nint>(1 + 2));
    showBoxed(only((rune)'a' + 1));
    showBoxed(only(1.5D * 2D));
    showBoxed(lastOf((any)(nint)1, (any)((nint)2), (any)((nint)(1 + 2))));
    showBoxed(lastOf<any>((nint)(1 + 2), (nint)(7 / 2)));
    var (k, v) = pairOf<any, any>((nint)(1 + 2), (@string)("x" + "y"));
    showBoxed(k);
    showBoxed(v);
    fmt.Println(slices.Contains(slice<float64>([3D]), (float64)(7 / 2)));
    fmt.Println(slices.Contains(slice<float64>([3D]), 1D + 2D));
    fmt.Println(slices.Index(slice<float64>([3D, 4.5D]), 9D / 2.0D));
    fmt.Println(slices.Contains(slice<anyInt>([3]), (anyInt)(1 + 2)));
    fmt.Println(slices.Contains(slice<uint8>([98]), (uint8)((rune)'a' + 1)));
    fmt.Println(slices.Contains(slice<any>([(nint)3, (rune)'b']), (any)((nint)(1 + 2))), slices.Contains(slice<any>([(nint)3, (rune)'b']), (any)((rune)'a' + 1)), slices.Contains(slice<any>([(@string)"ab"]), (any)((@string)("a" + "b"))));
    fmt.Println(slices.Index(slice<int64>([1, 8]), (int64)((int64)1 << 3)), slices.Contains(slice<nuint>([5]), (nuint)(anyThree + 2)), slices.Contains(slice<float32>([1.5F]), 3F / 2.0F));
    var s = append(slice<any>([]), (any)((nint)(1 + 2)), (any)((nint)(anyThree + 1)), (any)((rune)'a' + 1), (any)(7D / 2.0D));
    fmt.Printf("%T %T %T %T\n"u8, s[0], s[1], s[2], s[3]);
    fmt.Println(AreEqual(laterOf((any)(nint)1, (any)((nint)(1 + 2))), ((any)(nint)3)), max(1D + 2D, 2.5D), laterOf(2.5D, 1D + 2D), laterOf(1D + 2D, 2.5D));
}

partial struct anyFlag /*bool*/;

internal static V storeIn<K, V>(map<K, V> m, K k, V v) {
    k = k.ΔCopy();

    m[k] = v.ΔCopy();
    return m[k, builtin.GoZero<V>].ΔCopy();
}

internal static bool sameAs<T>(T a, T b) { return AreEqual(a, b); }

internal static void besideMore() {
    fmt.Println(slices.Contains(slice<nint>([3]), (nint)(7 / 2)), slices.Contains(slice<nint>([3]), (nint)(1 + 2)), slices.Contains(slice<int32>([98]), (rune)'a' + 1), slices.Contains(slice<rune>([98]), (rune)'a' + 1));
    fmt.Println(slices.Contains(slice<int64>([3]), (int64)(1 + 2)), slices.Contains(slice<int64>([3]), (int64)(7 % 4)), slices.Contains(slice<complex128>([3D]), 3D + 0D.i()), slices.Contains(slice<complex128>([2D.i()]), 2D.i()));
    fmt.Println(slices.Contains(slice<float64>([4.5D]), (float64)(7 / 2 + 1.5D)), slices.Contains(slice<float64>([3D]), (float64)(7 % 4)), slices.Contains(slice<float32>([3F]), (float32)(7 / 2)), slices.Contains(slice<float64>([98D]), (rune)'a' + 1D));
    fmt.Println(slices.Contains(slice<float64>([1D]), (float64)(/* 5 & 3 */ 1D)), slices.Contains<slice<float64>, float64>(slice<float64>([5D]), /* anyThree + 2 */ 5D), slices.Contains<slice<float64>, float64>(slice<float64>([1D]), (float64)(/* anyThree / 2 */ 1D)), slices.Contains(slice<float64>([-3D]), (float64)(-(7 / 2))));
    fmt.Println(slices.Contains(slice<any>([(@string)"ab", true]), (any)((@string)"ab")), slices.Contains(slice<any>([(@string)"ab", true]), (any)(true)), slices.Contains(slice<any>([(@string)"ab", true]), (any)(1 < 2)), slices.Contains(slice<any>([(nint)3, 2.5D]), (any)((nint)3)), slices.Contains<slice<any>, any>(slice<any>([(nint)3, 2.5D]), (any)((float64)(anyHalf))));
    fmt.Println(slices.Contains(slice<anyWide>([(nint)3, 2.5D]), (any)((nint)(1 + 2))), slices.Index(slice<anyFlag>([false, true]), (anyFlag)(1 < 2)), slices.Contains(slice<bool>([true]), 1 < 2));
    nint n = 4;
    showBoxed(laterOf((any)(nint)1, (any)(n > 2)));
    showBoxed(laterOf((anyWide)(nint)1, (any)((nint)(1 + 2))));
    showBoxed(storeIn(new map<@string, any>{}, (@string)("a" + "b"), (any)((nint)(1 + 2))));
    showBoxed(storeIn(new map<any, any>{}, (any)((nint)(1 + 2)), (any)((rune)'a' + 1)));
    showBoxed(storeIn(new map<float64, float64>{}, (float64)(7 / 2), (float64)(9 / 2)));
    fmt.Println(sameAs((any)(nint)3, (any)((nint)(1 + 2))), sameAs((any)((nint)(1 + 2)), (any)(nint)3), sameAs((any)(int32)98, (any)((rune)'a' + 1)), sameAs((any)true, (any)(n > 2)), sameAs(2.5D, 5D / 2.0D), sameAs((float32)2F, (float32)(5 / 2)));
    var p = @new<any>();
    p.ValueSlot = laterOf(p.ValueSlot, (any)((nint)(2 * 3)));
    showBoxed(p.ValueSlot);
    showBoxed(func([GoFunc("besideMore.func1")] any () => {
        return laterOf((any)default, (any)((nint)(10 - 3)));
    })());
}

} // end main_package
