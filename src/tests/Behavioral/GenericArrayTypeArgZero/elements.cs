namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct held {
    internal array<nint> id = new(3);
    internal nint n;
}

internal static slice<V> made<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{ return new slice<V>(2, () => GoArrayZero.Of<V, Vᴀ>()); }

private sealed class ᴀ1 : IGoArrayDims { public static nint[] Dims { get; } = [1]; }
private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }
private sealed class ᴀ5 : IGoArrayDims { public static nint[] Dims { get; } = [5]; }

internal static slice<V> madeCap<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    var s = new slice<V>(1, () => GoArrayZero.Of<V, Vᴀ>(), 3);
    return s[..3];
}

internal static slice<array<V>> madeOfArrays<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{ return GoReflect.WithElemDims(new slice<array<V>>(1, () => new(2, () => GoArrayZero.Of<V, Vᴀ>())), 2); }

internal static slice<slice<V>> madeNested<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    var s = new slice<slice<V>>(1);
    s[0] = new slice<V>(1, () => GoArrayZero.Of<V, Vᴀ>());
    return s;
}

internal static /*[2]*/ array<V> varArray<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    array<V> a = new(2, () => GoArrayZero.Of<V, Vᴀ>());
    return a.Clone();
}

private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

internal static /*[1][2]*/ array<array<V>> varNested<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    array<array<V>> a = new(1, () => new(2, () => GoArrayZero.Of<V, Vᴀ>()));
    return a.Clone();
}

internal static /*[2]*/ array<V> emptyLit<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{ return new V[]{}.array(2, () => GoArrayZero.Of<V, Vᴀ>()); }
internal static /*[2]*/ ж<array<V>> newArray<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{ return Ꮡ(new array<V>(2, () => GoArrayZero.Of<V, Vᴀ>())); }

internal static /*[2]*/ array<V> /*a*/ resultArray<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    array<V> a = new(2, () => GoArrayZero.Of<V, Vᴀ>());

    return a;
}

internal static /*[3]*/ array<V> shortLit<V, Vᴀ>(V one)
    where Vᴀ : IGoArrayDims
{ return new V[]{one.ΔCopy()}.array(3, () => GoArrayZero.Of<V, Vᴀ>()); }
internal static /*[3]*/ array<V> keyedLit<V, Vᴀ>(V one)
    where Vᴀ : IGoArrayDims
{ return new array<V>(3, () => GoArrayZero.Of<V, Vᴀ>()){[2] = one.ΔCopy()}; }
internal static slice<V> keyedSlice<V, Vᴀ>(V one)
    where Vᴀ : IGoArrayDims
{ return new slice<V>(3, () => GoArrayZero.Of<V, Vᴀ>()){[2] = one.ΔCopy()}; }
internal static /*[2]*/ array<V> fullLit<V>(V one) { return array<V>([one.ΔCopy(), one.ΔCopy()]); }

internal static /*[2]*/ array<V> missed<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    var m = GoReflect.WithMapElemDims(new map<@string, array<V>>{}, 2);
    return m["x", () => new array<V>(2, () => GoArrayZero.Of<V, Vᴀ>())].Clone();
}

internal static /*[2]*/ array<V> missedVia<M, V, Vᴀ>(M m)
    where M : /* ~map[string][2]V */ IMap<@string, array<V>>, ISupportMake<M>, new()
    where Vᴀ : IGoArrayDims
{ return m["x"u8, () => new array<V>(2, () => GoArrayZero.Of<V, Vᴀ>())].Clone(); }

internal partial struct localStruct_s<V> /*dyn*/ {
    internal array<V> a = new(2);
    internal nint n;
}

internal partial struct localStruct_type<V> /*dyn*/ {
    internal array<V> a = new(2);
}

internal static (V, nint) localStruct<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    V z = GoArrayZero.Of<V, Vᴀ>();
    localStruct_s<V> s = new();
    var made = new slice<localStruct_type<V>>(1, () => new());
    return (z, len(s.a) + (/* len(made[0].a) */ (nint)2));
}

internal static ж<V> address<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    var xs = new slice<V>(2, () => GoArrayZero.Of<V, Vᴀ>());
    return Ꮡ(xs, 1);
}

internal static (nint n, V last) ranged<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    nint n = default;
    V last = GoArrayZero.Of<V, Vᴀ>();

    foreach (var (_, vᴛ1) in range(new slice<V>(3, () => GoArrayZero.Of<V, Vᴀ>()))) {
        var v = vᴛ1.ΔCopy();

        n++;
        last = v;
    }
    return (n, last);
}

internal static slice<V> appended<V, Vᴀ>(V one)
    where Vᴀ : IGoArrayDims
{
    one = one.ΔCopy();

    return appendꓸꓸꓸ(slice<V>([one.ΔCopy()]), new slice<V>(2, () => GoArrayZero.Of<V, Vᴀ>()));
}

internal static V inLiteral<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{
    [GoFunc("inLiteral[...].func1")] slice<V> f() => new slice<V>(1, () => GoArrayZero.Of<V, Vᴀ>());
    return f()[0].ΔCopy();
}

internal static slice<V> forwarded<V, Vᴀ>()
    where Vᴀ : IGoArrayDims
{ return made<V, Vᴀ>(); }

internal static void rows<V, Vᴀ>(@string name, V one)
    where Vᴀ : IGoArrayDims
{
    one = one.ΔCopy();

    fmt.Println(name, (made<V, Vᴀ>()).OrTypedNilOf<slice<V>, golib.ᴀelem<Vᴀ>>(), (madeCap<V, Vᴀ>()).OrTypedNilOf<slice<V>, golib.ᴀelem<Vᴀ>>(), (madeOfArrays<V, Vᴀ>()).OrTypedNil(2L), (madeNested<V, Vᴀ>()).OrTypedNilOf<slice<slice<V>>, golib.ᴀelem<Vᴀ>>());
    var evalᴛ1 = varArray<V, Vᴀ>();
    var evalᴛ2 = varNested<V, Vᴀ>();
    var evalᴛ3 = emptyLit<V, Vᴀ>();
    var evalᴛ4 = newArray<V, Vᴀ>();
    var evalᴛ5 = resultArray<V, Vᴀ>();
    fmt.Println(name, evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4.Value.Clone(), evalᴛ5);
    fmt.Println(name, shortLit<V, Vᴀ>(one), keyedLit<V, Vᴀ>(one), (keyedSlice<V, Vᴀ>(one)).OrTypedNilOf<slice<V>, golib.ᴀelem<Vᴀ>>(), fullLit(one));
    var (n, last) = ranged<V, Vᴀ>();
    var evalᴛ6 = address<V, Vᴀ>();
    var evalᴛ7 = appended<V, Vᴀ>(one);
    var evalᴛ8 = inLiteral<V, Vᴀ>();
    var evalᴛ9 = forwarded<V, Vᴀ>();
    fmt.Println(name, (evalᴛ6.ValueSlot.ΔCopy()).OrTypedNilOf<V, Vᴀ>(), n, (last).OrTypedNilOf<V, Vᴀ>(), evalᴛ7.OrTypedNilOf<slice<V>, golib.ᴀelem<Vᴀ>>(), (evalᴛ8).OrTypedNilOf<V, Vᴀ>(), evalᴛ9.OrTypedNilOf<slice<V>, golib.ᴀelem<Vᴀ>>());
    var (z, count) = localStruct<V, Vᴀ>();
    fmt.Println(name, missed<V, Vᴀ>(), missedVia<map<@string, array<V>>, V, Vᴀ>(GoReflect.WithMapElemDims(new map<@string, array<V>>{}, 2)), (z).OrTypedNilOf<V, Vᴀ>(), count);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }
private sealed class ᴀ2_2 : IGoArrayDims { public static nint[] Dims { get; } = [2, 2]; }

internal static void elements() {
    rows<array<nint>, ᴀ3>("[3]int", array<nint>([1, 2, 3]));
    rows<array<array<nint>>, ᴀ2_2>("[2][2]int", new array<nint>[]{array<nint>(2, [1]), array<nint>(2, [2])}.array());
    rows<array<held>, ᴀ2>("[2]held", new held[]{new(n: 1)}.array(2, () => new()));
    rows<held, ᴀnone>("held", new held(n: 1));
    rows<nint, ᴀnone>("int", 1);
    rows<slice<nint>, ᴀnone>("[]int", slice<nint>([1]));
    rows<@string, ᴀnone>("string", (@string)"s");

    var s = made<array<nint>, ᴀ3>();
    s[0][1] = 7;
    address<array<nint>, ᴀ3>().Assign(array<nint>(3, [9]));
    var a = varArray<array<nint>, ᴀ4>();
    a[1][3] = 8;
    fmt.Println(s.OrTypedNil(3L), a.Clone(), len(made<array<nint>, ᴀ1>()[1]), len(made<array<nint>, ᴀ5>()[1]));
}

} // end main_package
