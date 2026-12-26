namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct kept<T> {
    public T V;
}

internal static ж<T> Ptr<T>(this ж<kept<T>> Ꮡb) { return Ꮡb.ᏑV; }

partial struct pair {
    public nint N;
    public array<nint> A = new(2);
}

internal static partial T storeField<T, Tᴀ>(T v, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    var b = Ꮡ(new kept<T>(v.ΔCopy()));
    var p = Ꮡ(b.V.ΔCopy());
    change(b.ᏑV);
    return p.ValueSlot.ΔCopy();
}

internal static partial (T, T) storeParam<T, Tᴀ>(T v, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var p = Ꮡ(v.ΔCopy());
    change(p);
    return (v, p.ValueSlot.ΔCopy());
}

internal static partial (T, T) storeParamThenAddr<T, Tᴀ>(T vʗp, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var p = Ꮡ(v.ΔCopy());
    change(Ꮡv);
    return (v.ΔCopy(), p.ValueSlot.ΔCopy());
}

internal static ж<T> storeOnlyParam<T, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var p = Ꮡ(v.ΔCopy());
    return p;
}

internal static partial (T, T) storeTwice<T, Tᴀ>(T v, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var p = Ꮡ(v.ΔCopy());
    var q = Ꮡ(v.ΔCopy());
    change(p);
    return (p.ValueSlot.ΔCopy(), q.ValueSlot.ΔCopy());
}

internal static partial T storeMethod<T, Tᴀ>(T v, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    var b = Ꮡ(new kept<T>(v.ΔCopy()));
    var p = Ꮡ(b.Ptr().ValueSlot.ΔCopy());
    change(b.ᏑV);
    return p.ValueSlot.ΔCopy();
}

internal static partial T storeElem<T, Tᴀ>(slice<T> vs, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    var p = Ꮡ(vs[0].ΔCopy());
    change(Ꮡ(vs, 0));
    return p.ValueSlot.ΔCopy();
}

internal static partial (T, T) storeDeref<T, Tᴀ>(ж<T> Ꮡq, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    ref var q = ref Ꮡq.DerefOrNull();

    var p = Ꮡ(q.ΔCopy());
    change(Ꮡq);
    return (p.ValueSlot.ΔCopy(), q.ΔCopy());
}

internal static partial (T, T) storeMapped<T, Tᴀ>(map<@string, T> m, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    var p = Ꮡ(m["k", () => GoArrayZero.Of<T, Tᴀ>()].ΔCopy());
    change(p);
    return (p.ValueSlot.ΔCopy(), m["k", () => GoArrayZero.Of<T, Tᴀ>()].ΔCopy());
}

internal static partial T storeCalled<T, Tᴀ>(Func<T> f, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    var p = Ꮡ(f());
    change(p);
    return p.ValueSlot.ΔCopy();
}

internal static partial (T, T) storeApart<T, Tᴀ>(T v, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var p = GoArrayZero.New<T, Tᴀ>();
    fmt.Print("");
    p.ValueSlot = v.ΔCopy();
    change(p);
    return (v, p.ValueSlot.ΔCopy());
}

internal static partial (T, T) storeLocal<T, Tᴀ>(T v, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var w = v;
    var p = Ꮡ(w.ΔCopy());
    change(p);
    return (w, p.ValueSlot.ΔCopy());
}

internal static partial (kept<T>, kept<T>) storeBoxed<T>(T v, Action<ж<kept<T>>> change) {
    var b = new kept<T>(v.ΔCopy());
    var p = Ꮡ(b.ΔClone());
    change(p);
    return (b, p.Value.ΔClone());
}

internal static void storeAll<T, Tᴀ>(@string name, Func<T> v, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    fmt.Println(name, "field", (storeField<T, Tᴀ>(v(), change)).OrTypedNilOf<T, Tᴀ>());
    fmt.Print(name, " param ");
    var (ᴛ1, ᴛ2) = storeParam<T, Tᴀ>(v(), change);
    fmt.Println((ᴛ1).OrTypedNilOf<T, Tᴀ>(), (ᴛ2).OrTypedNilOf<T, Tᴀ>());
    fmt.Print(name, " paramThenAddr ");
    var (ᴛ3, ᴛ4) = storeParamThenAddr<T, Tᴀ>(v(), change);
    fmt.Println((ᴛ3).OrTypedNilOf<T, Tᴀ>(), (ᴛ4).OrTypedNilOf<T, Tᴀ>());
    fmt.Println(name, "onlyParam", (storeOnlyParam<T, Tᴀ>(v()).ValueSlot.ΔCopy()).OrTypedNilOf<T, Tᴀ>());
    fmt.Print(name, " twice ");
    var (ᴛ5, ᴛ6) = storeTwice<T, Tᴀ>(v(), change);
    fmt.Println((ᴛ5).OrTypedNilOf<T, Tᴀ>(), (ᴛ6).OrTypedNilOf<T, Tᴀ>());
    fmt.Println(name, "method", (storeMethod<T, Tᴀ>(v(), change)).OrTypedNilOf<T, Tᴀ>());
    fmt.Println(name, "elem", (storeElem<T, Tᴀ>(slice<T>([v()]), change)).OrTypedNilOf<T, Tᴀ>());
    ref var x = ref heap<T>(v(), out var Ꮡx);
    fmt.Print(name, " deref ");
    var (ᴛ7, ᴛ8) = storeDeref<T, Tᴀ>(Ꮡx, change);
    fmt.Println((ᴛ7).OrTypedNilOf<T, Tᴀ>(), (ᴛ8).OrTypedNilOf<T, Tᴀ>());
    fmt.Print(name, " mapped ");
    var (ᴛ9, ᴛ10) = storeMapped<T, Tᴀ>(new map<@string, T>{["k"] = v()}, change);
    fmt.Println((ᴛ9).OrTypedNilOf<T, Tᴀ>(), (ᴛ10).OrTypedNilOf<T, Tᴀ>());
    fmt.Println(name, "called", (storeCalled<T, Tᴀ>(v, change)).OrTypedNilOf<T, Tᴀ>());
    fmt.Print(name, " apart ");
    var (ᴛ11, ᴛ12) = storeApart<T, Tᴀ>(v(), change);
    fmt.Println((ᴛ11).OrTypedNilOf<T, Tᴀ>(), (ᴛ12).OrTypedNilOf<T, Tᴀ>());
    fmt.Print(name, " local ");
    var (ᴛ13, ᴛ14) = storeLocal<T, Tᴀ>(v(), change);
    fmt.Println((ᴛ13).OrTypedNilOf<T, Tᴀ>(), (ᴛ14).OrTypedNilOf<T, Tᴀ>());
    fmt.Print(name, " boxed ");
    var (ᴛ15, ᴛ16) = storeBoxed(v(), [GoFunc("storeAll[...].func1")] (ж<kept<T>> b) => {
        change(b.ᏑV);
    });
    fmt.Println(ᴛ15, ᴛ16);
}

internal static void stores() {
    storeAll<nint, ᴀnone>("int", [GoFunc("stores.func1")] nint () => 1, [GoFunc("stores.func2")] (ж<nint> p) => {
        p.Value = 9;
    });
    storeAll<array<nint>, ᴀ2>("array", [GoFunc("stores.func3")] [return: GoSigDims("func()([2])")] array<nint> () => array<nint>([1, 2]), [GoFunc("stores.func4")] ([GoArrayDims(2)] ж<array<nint>> p) => {
        p.Value[0] = 9;
    });
    storeAll<array<array<nint>>, ᴀ2_2>("nested", [GoFunc("stores.func5")] [return: GoSigDims("func()([2][2])")] array<array<nint>> () => new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array(), [GoFunc("stores.func6")] ([GoArrayDims(2, 2)] ж<array<array<nint>>> p) => {
        p.Value[1][0] = 9;
    });
    storeAll<pair, ᴀnone>("struct", [GoFunc("stores.func7")] pair () => new pair(1, array<nint>([1, 2])), [GoFunc("stores.func8")] (ж<pair> p) => {
        (p.N, p.A[1]) = (8, 9);
    });
    storeAll<slice<nint>, ᴀnone>("slice", [GoFunc("stores.func9")] slice<nint> () => slice<nint>([1, 2]), [GoFunc("stores.func10")] (ж<slice<nint>> p) => {
        (p.ValueSlot)[0] = 9;
    });
    storeAll<@string, ᴀnone>("string", [GoFunc("stores.func11")] @string () => "a", [GoFunc("stores.func12")] (ж<@string> p) => {
        p.Value += "b"u8;
    });
}

} // end main_package
