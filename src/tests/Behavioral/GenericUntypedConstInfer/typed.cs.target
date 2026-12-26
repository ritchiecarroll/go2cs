namespace go;

using fmt = fmt_package;
using slices = slices_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct small /*num:uint8*/;

partial struct wide /*num:uint64*/;

partial struct label /*@string*/;

partial struct flag /*bool*/;

internal static readonly @string prefix = "p"u8;
internal static UntypedInt most => 200;

partial struct cell<T> {
    internal T v;
}

internal static ж<cell<T>> set<T>(this ж<cell<T>> Ꮡc, T v) {
    ref var c = ref Ꮡc.DerefOrNull();

    global::go.golib.GoValueAssign.CopyInto(ref c.v, v);
    return Ꮡc;
}

internal static T second<T>(T a, T b) {
    b = b.ΔCopy();

    return b;
}

internal static T last<T>(T a, params variadic<T> moreʗp) {
    var more = moreʗp.sslice();

    return more[len(more) - 1].ΔCopy();
}

internal static S grow<S, T>(S s, T v)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{ return append(s, v.ΔCopy()); }

internal static T through<T>(ref T p, T v) {
    global::go.golib.GoValueAssign.CopyInto(ref p, v);
    return p.ΔCopy();
}

internal static partial T called<T>(Func<T, T> f, T v) { return f(v); }

internal static V value<K, V>(K k, V a, V b) {
    b = b.ΔCopy();

    return b;
}

internal static void typed(@string name, params ꓸꓸꓸany vsʗp) {
    var vs = vsʗp.sslice();

    fmt.Print(name);
    foreach (var (_, v) in range(vs)) {
        fmt.Printf(" %T=%v"u8, v, v);
    }
    fmt.Println();
}

internal static void typedArguments() {
    UntypedInt local = 3;
    nint n = 4;
    var s = (small)5;

    var wraps = second(s, (small)(200 + 50));
    wraps += 10;
    typed("defined over uint8:", wraps, second(s, (small)(1 + 2)), second((small)(1 + 2), s), second(s, (small)(3)), second(s, (small)(-(-3))), second(s, (small)((small)(uint8)(1 << 3))), second(s, (small)((rune)'a' + 1)), second<small>(s, (small)(most + 1)), second<small>(s, (small)(local + 1)));
    typed("shapes:", last(s, (small)1, (small)(1 + 2)), grow<slice<small>, small>(slice<small>([1]), (small)(most + 1)), through(ref s, (small)(2 * 3)), called([GoFunc("typedArguments.func1")] small (small v) => (small)(v + 1), (small)(200 + 55)), value((@string)"k", s, (small)(1 + 1)), (Ꮡ(new cell<small>())).set((small)(1 + 2)).v);
    typed("other widths:", second((wide)1, (wide)(1099511627776L + 1)), second<uint32>((uint32)1, (uint32)(most * 2)), second((nuint)1, (nuint)(1 + 2)), second((uint8)1, (uint8)(2 * 3)), second((uintptr)1, (uintptr)((uintptr)1 << 4)), grow(slice<float32>([1F]), (float32)(1 << 3)));
    typed("strings:", second((label)(@string)"a", (label)(prefix)), second((label)(@string)"a", (label)(prefix + "x")), second((label)("a" + prefix), (label)(@string)"b"), second((label)(@string)"a", (label)((@string)"q")));
    typed("bools:", second((flag)true, (flag)(n > 2)), second((flag)(n < 2), (flag)true), second((flag)true, (flag)((flag)((bool)((flag)(!(bool)(n > 2)))  ||  (bool)(n == 4)))), second((flag)false, (flag)((flag)((bool)true  &&  (bool)(1 < 2)))));
    typed("slices:", slices.Index(slice<small>([1, 3]), (small)(1 + 2)), slices.Contains(slice<label>([(@string)"pq"]), (label)(prefix + "q")), slices.Insert<slice<small>, small>(slice<small>([1]), 0, (small)(most + 1), (small)(2 * 3)));
    typed("as they were:", second<nint>(1, 1 + 2), second((int64)1, 1 + 2), second(1.5D, 1D + 2D), second((@string)"a", prefix + "b"), second(n > 2, n < 2), second((rune)'a', (rune)'a' + 1));
}

} // end main_package
