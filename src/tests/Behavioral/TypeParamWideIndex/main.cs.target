namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

partial struct i64 /*num:int64*/;
partial struct u32 /*num:uint32*/;
partial struct u64 /*num:uint64*/;
partial struct uptr /*num:uintptr*/;
partial struct small /*num:int8*/;
partial struct word /*num:nuint*/;

partial struct names /*[]@string*/;
partial struct bytes /*[]byte*/;
partial struct text /*@string*/;
partial struct triple /*[3]nint*/;
partial struct counts /*map[@string, nint]*/;

internal static slice<E> every<S, E>(S s, int64 a, nuint b, uint32 c, uintptr d, uint64 e, i64 f, u32 g, uptr h, small j, word k, u64 l, int32 m, uint8 n, uint16 o)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    return slice<E>([s[(nint)(a)].ΔCopy(), s[b].ΔCopy(), s[c].ΔCopy(), s[d].ΔCopy(), s[e].ΔCopy(), s[(nint)(f)].ΔCopy(), s[g].ΔCopy(), s[h].ΔCopy(), s[j].ΔCopy(), s[k].ΔCopy(), s[l].ΔCopy(), s[m].ΔCopy(), s[n].ΔCopy(), s[o].ΔCopy(), s[0].ΔCopy(), s[len(s) - 1].ΔCopy()]);
}

internal static void store<S, E>(S s, E e, int64 a, nuint b, uint32 c, uintptr d, i64 f, uptr g, uint64 h)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    e = e.ΔCopy();

    assign(ref s[(nint)(a)], e);
    assign(ref s[b], e);
    assign(ref s[c], e);
    assign(ref s[d], e);
    assign(ref s[(nint)(f)], e);
    assign(ref s[g], e);
    assign(ref s[h], e);
}

internal static void windows<S, E>(S s, int64 a, nuint b, uint32 c, uintptr d, i64 f, uptr g, uint64 h, word k)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    fmt.Println(builtin.subslice<S, E>(s, (nint)(a)), builtin.subslice<S, E>(s, 0, b), builtin.subslice<S, E>(s, 1, (nint)(c)), builtin.subslice<S, E>(s, d), builtin.subslice<S, E>(s, 0, (nint)(f)), builtin.subslice<S, E>(s, (uint64)(g)), builtin.subslice3<S, E>(s, 0, h, 3), builtin.subslice3<S, E>(s, 0, b, h), builtin.subslice<S, E>(s, (uint64)(k)), builtin.subslice<S, E>(s, (nint)(a), h));
}

internal static void update<S, E>(S s, uint64 i, int64 j)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where E : /* ~int */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{
    s[i] += builtin.ConvertToType<E>(2);
    s[i]++;
    s[(nint)(j)]--;
    (s[i], s[(nint)(j)]) = (s[(nint)(j)], s[i]);
}

internal static (ж<E>, ж<E>) address<S, E>(S s, uint64 i, int64 j)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    return (Ꮡ(s, i), Ꮡ(s, (nint)(j)));
}

internal static (E, S) byKind<S, E, I>(S s, I i)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where I : /* ~int64 | ~uint8 | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{
    return (s[(nint)(builtin.ConvertToUInt64<I>(i))].ΔCopy(), builtin.subslice<S, E>(s, global::go.golib.SliceBound.Of(i)));
}

internal static (E, E) @fixed<A, E>(A a, uint64 i, int64 j)
    where A : /* ~[3]E */ IArray<E>, new()
{
    a = a.ΔCopy();

    a[i] = a[(nint)(j)].ΔCopy();

    return (a[i].ΔCopy(), a[0].ΔCopy());
}

internal static nint behind<A>(ref A a, uint64 i, int64 j)
    where A : /* ~[3]int */ IArray<nint>, new()
{
    (a)[i] += (a)[(nint)(j)];

    return (a)[i];
}

internal static void either<T>(T s, int64 a, nuint b, uint32 c, uintptr d, uint64 e, i64 f, uptr g)
    where T : /* ~string | ~[]byte */ IByteSeq<T, byte>, new()
{
    fmt.Println(s[(nint)(a)], s[b], s[c], s[d], s[e], s[(nint)(f)], s[g], len(s.slice((nint)(a))), len(s.slice(0, b)), len(s.slice((nint)(c), d)), len(s.slice(e)), len(s.slice((nint)(f), (uint64)(g))));
}

internal static (byte, byte, T) letters<T>(T s, uint64 i, int64 j)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return (s[i], s[(nint)(j)], s.slice(i));
}

internal static (byte, byte, T) octets<T>(T s, uint64 i, int64 j)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{
    return (s[i], s[(nint)(j)], builtin.subslice<T, byte>(s, (nint)(j), i));
}

internal static (E, E) nested<S, E>(slice<S> s, uint64 i, uint64 j, int64 k)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    return (s[i][j].ΔCopy(), s[(nint)(k)][(nint)(k)].ΔCopy());
}

internal static V keyed<M, V>(M m, uint64 i)
    where M : /* ~map[uint64]V */ IMap<uint64, V>, ISupportMake<M>, new()
{
    return m[i, builtin.GoZero<V>].ΔCopy();
}

internal static partial void caught(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("caught.func1")] () => {
        fmt.Println(what, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void caughtConst(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("caughtConst.func1")] () => {
        var (text, _, _) = strings.Cut(fmt.Sprint(recover()), " [");
        fmt.Println(what, text);
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static uint64 wide = ((uint64)1 << 40);

internal static void past<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var (u, i) = (((uint64)1 << 63) + 5, (int64)(-1));
    caught("uint64", [GoFunc("past[...].func1")] () => {
        _ = s[u];
    });
    caught("uint64 low bits", [GoFunc("past[...].func2")] () => {
        _ = s[wide];
    });
    caughtConst("uint64 constant", [GoFunc("past[...].func3")] () => {
        _ = s[((uint64)1 << 32)];
    });
    caught("int64", [GoFunc("past[...].func4")] () => {
        _ = s[(nint)(i)];
    });
    caught("int64 low bits", [GoFunc("past[...].func5")] () => {
        _ = s[(nint)((int64)wide)];
    });
    caughtConst("int64 constant", [GoFunc("past[...].func6")] () => {
        _ = s[(nint)(1099511627776L)];
    });
    caught("store", [GoFunc("past[...].func7")] () => {
        E zero = builtin.GoZero<E>();
        assign(ref s[u], zero);
    });
    caught("address", [GoFunc("past[...].func8")] () => {
        _ = Ꮡ(s, u);
    });
    caught("low", [GoFunc("past[...].func9")] () => {
        _ = builtin.subslice<S, E>(s, wide);
    });
    caught("high", [GoFunc("past[...].func10")] () => {
        _ = builtin.subslice<S, E>(s, 0, wide);
    });
    caughtConst("low constant", [GoFunc("past[...].func11")] () => {
        _ = builtin.subslice<S, E>(s, (nint)((uint64)1 << 40));
    });
    caughtConst("high constant", [GoFunc("past[...].func12")] () => {
        _ = builtin.subslice<S, E>(s, 0, (nint)((uint64)1 << 40));
    });
    caught("max", [GoFunc("past[...].func13")] () => {
        _ = builtin.subslice3<S, E>(s, 0, 1, (nint)((uint32)7));
    });
}

internal static void pastText<T>(T s)
    where T : /* ~string | ~[]byte */ IByteSeq<T, byte>, new()
{
    var (u, i) = (((uint64)1 << 63) + 5, (int64)(-1));
    caught("text uint64", [GoFunc("pastText[...].func1")] () => {
        _ = s[u];
    });
    caught("text int64", [GoFunc("pastText[...].func2")] () => {
        _ = s[(nint)(i)];
    });
    caught("text low", [GoFunc("pastText[...].func3")] () => {
        _ = s.slice(wide);
    });
    caughtConst("text low constant", [GoFunc("pastText[...].func4")] () => {
        _ = s.slice((nint)((uint64)1 << 40));
    });
}

internal static void pastArray<A, E>(A a)
    where A : /* ~[3]E */ IArray<E>, new()
{
    a = a.ΔCopy();

    var (u, i) = (((uint64)1 << 63) + 5, (int64)(-1));
    caught("array uint64", [GoFunc("pastArray[...].func1")] () => {
        _ = a[u];
    });
    caught("array int64", [GoFunc("pastArray[...].func2")] () => {
        _ = a[(nint)(i)];
    });
}

partial struct box<E> {
    internal slice<E> v;
}

partial struct pair<S, E>
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    internal S Δslice;
    internal slice<E> v;
}

partial struct table<K, V> {
    internal map<K, V> m;
}

internal static (box<E>, ж<box<E>>, pair<S, E>) boxed<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    return (new box<E>(v: new slice<E>(s)), Ꮡ(new box<E>(new slice<E>(s))), new pair<S, E>(Δslice: s, v: new slice<E>(builtin.subslice<S, E>(s, 1))));
}

internal static (slice<slice<E>>, map<nint, slice<E>>, /*[2]*/ array<slice<E>>, slice<ж<box<E>>>) collected<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    return (slice<slice<E>>([new slice<E>(s), new slice<E>(builtin.subslice<S, E>(s, 1)), default]), new map<nint, slice<E>>{[1] = new slice<E>(s)}, new array<slice<E>>(2){[1] = new slice<E>(s)}, slice<ж<box<E>>>([Ꮡ(new box<E>(new slice<E>(s))), Ꮡ(new box<E>(v: new slice<E>(s)))]));
}

internal static box<E> keep<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    return new box<E>(new slice<E>(s));
}

internal partial struct unnamed_x<E> /*dyn*/ {
    internal slice<E> a, b;
}

internal static slice<E> unnamed<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var x = new unnamed_x<E>(new slice<E>(s), new slice<E>(builtin.subslice<S, E>(s, 1)));

    return x.b;
}

internal static slice<E> sent<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var c = new channel<slice<E>>(2);
    c.ᐸꟷ(new slice<E>(s));

    var cᴛ1 = c.ᐸꟷ(new slice<E>(builtin.subslice<S, E>(s, 1)), ꓸꓸꓸ);
    switch (builtin.trySelect(cᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}

    ᐸꟷ(c);

    return ᐸꟷ(c);
}

internal static slice<slice<E>> /*r*/ joined<S, E>(params variadic<S> ssʗp)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    slice<slice<E>> r = default;
    var ss = ssʗp.sslice();

    foreach (var (_, s) in range(ss)) {
        r = appendꓸꓸꓸ(r, slice<slice<E>>([new slice<E>(s), new slice<E>(builtin.subslice<S, E>(s, 0, 1))]));
    }

    return r;
}

internal static (table<K, V>, slice<map<K, V>>) tabled<M, K, V>(M m)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    return (new table<K, V>(m.AsMap()), slice<map<K, V>>([m.AsMap()]));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string abcdefˢ = "abcdef"u8;
private static readonly @string abcˢ = "abc"u8;

internal static void main() {
    var seven = slice<nint>([10, 11, 12, 13, 14, 15, 16]);
    fmt.Println(every<slice<nint>, nint>(seven, 1, 2, 3, 4, 5, 6, 5, 4, 3, 2, 1, 0, 1, 2));
    fmt.Println(every<names, @string>(new names(new @string[]{"a", "b"}.slice()), 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0));
    store(seven, (nint)9, 0, 1, 2, 3, 4, 5, 6);
    fmt.Println(seven);
    windows<slice<nint>, nint>(slice<nint>([1, 2, 3, 4, 5, 6, 7]), 1, 2, 3, 1, 2, 3, 3, 1);

    var three = slice<nint>([1, 2, 3]);
    update<slice<nint>, nint>(three, 2, 0);
    fmt.Println(three);

    var (p, q) = address<slice<nint>, nint>(three, 2, 1);
    (p.Value, q.Value) = (8, 7);
    fmt.Println(three);

    var (first, rest) = byKind<names, @string, uint8>(new names(new @string[]{"a", "b", "c"}.slice()), (uint8)1);
    fmt.Printf("%v %T %v\n"u8, first, rest, rest);
    var (ᴛ1, ᴛ2) = byKind<slice<nint>, nint, int64>(three, (int64)2);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = byKind<slice<nint>, nint, uint64>(three, (uint64)0);
    fmt.Println(ᴛ3, ᴛ4);

    var (ᴛ5, ᴛ6) = @fixed<array<nint>, nint>(array<nint>([1, 2, 3]), 2, 1);
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = @fixed<array<@string>, @string>(array<@string>(["x", "y", "z"]), 0, 2);
    fmt.Println(ᴛ7, ᴛ8);
    var Δarray = new triple(new nint[]{1, 2, 3}.array());
    fmt.Println(behind(ref Δarray, 2, 0), Δarray.Clone());

    either(abcdefˢ, 1, 2, 3, 4, 5, 1, 2);
    either((text)(@string)abcdefˢ, 1, 2, 3, 4, 5, 1, 2);
    either(slice<byte>("abcdef"u8), 1, 2, 3, 4, 5, 1, 2);
    either((bytes)slice<byte>((@string)"abcdef"u8), 1, 2, 3, 4, 5, 1, 2);
    var (ᴛ9, ᴛ10, ᴛ11) = letters((text)(@string)abcˢ, 1, 2);
    fmt.Println(ᴛ9, ᴛ10, ᴛ11);
    var (ᴛ12, ᴛ13, ᴛ14) = octets((bytes)slice<byte>((@string)"abc"u8), 2, 1);
    fmt.Println(ᴛ12, ᴛ13, ᴛ14);
    var (ᴛ15, ᴛ16) = nested<slice<nint>, nint>(slice<slice<nint>>([[1], [2, 3]]), 1, 0, 1);
    fmt.Println(ᴛ15, ᴛ16);
    fmt.Println(keyed<map<uint64, @string>, @string>(new map<uint64, @string>{[3] = "three"}, 3));

    past<slice<nint>, nint>(slice<nint>([1]));
    past<names, @string>(new names(new @string[]{"a"}.slice()));
    pastText((@string)"a");
    pastText((bytes)slice<byte>((@string)"a"u8));
    pastArray<array<nint>, nint>(new nint[]{}.array(3));
    pastArray<triple, nint>(new triple(new nint[3].array()));

    var list = new names(new @string[]{"a", "b"}.slice());
    var (a, b, c) = boxed<names, @string>(list);
    a.v[0] = "A";
    c.v[0] = "B";
    fmt.Printf("%v %v %v %v %T %T\n"u8, list, a, b.Value, c, a.v, c.Δslice);

    var (d, e, f, g) = collected<names, @string>(list);
    d[0][0] = "D";
    e[1][1] = "E";
    fmt.Println(list, d, e, f, g[0].Value, g[1].Value, d[2] == nil);
    fmt.Println(unnamed<names, @string>(list), sent<names, @string>(list), joined<names, @string>(list, list[1..]));

    var m = new counts(new map<@string, nint>{["a"] = 1});
    var (t, ms) = tabled<counts, @string, nint>(m);
    t.m["b"] = 2;
    ms[0].Set("c", 3);
    fmt.Printf("%v %v %T %T\n"u8, m, len(ms[0]), t.m, ms[0]);

    var (none, _) = tabled<counts, @string, nint>((counts)default);
    fmt.Println(none.m == nil, keep<names, @string>((names)default).v == nil, keep<names, @string>(new names(new @string[]{}.slice())).v == nil);
}

} // end main_package
