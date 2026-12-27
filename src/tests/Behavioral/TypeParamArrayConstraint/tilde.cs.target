global using tildeArms_Q = go.array<byte>;
global using namedArgs_Q = go.main_package.addr;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Quad<ΔT> {
    //  Type constraints: ~[4]byte
    // Derived operators: none
}

partial interface Nested<ΔT> {
    //  Type constraints: ~[2][3]int
    // Derived operators: none
}

internal static void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANICS", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct cell<T>
    where T : /* Quad */ IArray<byte>, new()
{
    internal nint n;
    internal T v = builtin.ArrayZero<T, byte>(4);
}

partial struct deep<T>
    where T : /* Quad */ IArray<byte>, new()
{
    internal cell<T> c;
    internal array<T> a = new(2, () => builtin.ArrayZero<T, byte>(4));
    internal ж<T> p;
}

partial struct emb<T>
    where T : /* Quad */ IArray<byte>, new()
{
    /*embed*/ internal cell<T> cell;
    internal @string k;
}

partial struct grid<T>
    where T : /* Nested */ IArray<array<nint>>, new()
{
    internal T g = builtin.ArrayZero<T, array<nint>>(2, () => new(3));
}

internal static T declared<T, Tᴀ>()
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    T v = GoArrayZero.Of<T, Tᴀ>();
    return v;
}

internal static (T v, error err) named<T, Tᴀ>()
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    T v = GoArrayZero.Of<T, Tᴀ>();
    error err = default;

    return (v, err);
}

internal static T newOf<T, Tᴀ>()
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{ return GoArrayZero.New<T, Tᴀ>().ValueSlot; }

internal static T missed<T, Tᴀ>(map<@string, T> m)
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{ return m["x", () => GoArrayZero.Of<T, Tᴀ>()].ΔCopy(); }

internal static (T, bool) missedOK<T, Tᴀ>(map<@string, T> m)
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    var (v, ok) = m["x", () => GoArrayZero.Of<T, Tᴀ>(), ꟷ].ΔCopy();
    return (v, ok);
}

internal static T closed<T>()
    where T : /* Quad */ IArray<byte>, new()
{
    var c = new channel<T>(0, ChanCargo.Of(null, new nint[] { 4 }));
    close(c);
    return ᐸꟷ(c);
}

internal static T asserted<T, Tᴀ>(any x)
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    var (v, _) = x._<T>(ᐧ, Tᴀ.Dims);
    return v.ΔCopy();
}

internal static slice<T> made<T, Tᴀ>()
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{ return new slice<T>(2, () => GoArrayZero.Of<T, Tᴀ>()); }

internal static slice<T> grown<T, Tᴀ>()
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    slice<T> s = default;
    s = appendꓸꓸꓸ(s, new slice<T>(2, () => GoArrayZero.Of<T, Tᴀ>()));
    return s.slice(0, cap(s))[..2];
}

internal static /*[2]*/ array<T> Δarray<T, Tᴀ>()
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    array<T> a = new(2, () => GoArrayZero.Of<T, Tᴀ>());
    return a.Clone();
}

internal static cell<T> literal<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return new cell<T>(n: 1); }

internal static cell<T> empty<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return new cell<T>(); }

internal static cell<T> declaredCell<T>()
    where T : /* Quad */ IArray<byte>, new()
{
    cell<T> c = new();
    return c;
}

internal static ж<cell<T>> newCell<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return @new<cell<T>>(); }

internal static ж<cell<T>> ptrLiteral<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return Ꮡ(new cell<T>()); }

internal static slice<cell<T>> madeCells<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return new slice<cell<T>>(1, () => new()); }

internal static cell<T> missedCell<T>(map<nint, cell<T>> m)
    where T : /* Quad */ IArray<byte>, new()
{ return m[0].ΔClone(); }

internal static deep<T> inDeep<T>()
    where T : /* Quad */ IArray<byte>, new()
{
    deep<T> d = new();
    return d.ΔClone();
}

internal static deep<T> deepLit<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return new deep<T>(); }

internal static emb<T> embedded<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return new emb<T>(k: "k"); }

internal partial struct local_loc<T> /*dyn*/ {
    internal T v;
    internal nint n;
}

internal static any local<T>()
    where T : /* Quad */ IArray<byte>, new()
{
    local_loc<T> l = new local_loc<T>(v: builtin.ArrayZero<T, byte>(4));
    return l;
}

internal partial struct anon_s<T> /*dyn*/ {
    public T V;
}

internal static any anon<T>()
    where T : /* Quad */ IArray<byte>, new()
{
    anon_s<T> s = new anon_s<T>(V: builtin.ArrayZero<T, byte>(4));
    return s;
}

internal static /*[2]*/ array<cell<T>> arrOfCells<T>()
    where T : /* Quad */ IArray<byte>, new()
{ return new cell<T>[]{}.array(2, () => new()); }

internal static slice<T> sliceLit<T, Tᴀ>()
    where T : /* Quad */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{ return new slice<T>(3, () => GoArrayZero.Of<T, Tᴀ>()){[2] = builtin.ArrayToType<T, byte>(new byte[]{}.array(4))}; }

internal static slice<T> cleared<T>(T t)
    where T : /* Quad */ IArray<byte>, new()
{
    var s = slice<T>([t.ΔCopy()]);
    clear(s);
    return s;
}

internal static T nestedZero<T, Tᴀ>()
    where T : /* Nested */ IArray<array<nint>>, new()
    where Tᴀ : IGoArrayDims
{
    T v = GoArrayZero.Of<T, Tᴀ>();
    return v;
}

private sealed class ᴀ2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2, 3]; }

internal static grid<T> nestedCell<T>()
    where T : /* Nested */ IArray<array<nint>>, new()
{ return new grid<T>(); }

internal static T reset⁔<T>(/*this*/ ref cell<T> c)
    where T : /* Quad */ IArray<byte>, new()
{
    T z = builtin.ArrayZero<T, byte>(4);
    global::go.golib.GoValueAssign.CopyInto(ref c.v, z);
    return c.v.ΔCopy();
}

internal static T get⁔<T>(/*this*/ cell<T> c)
    where T : /* Quad */ IArray<byte>, new()
{ return c.v.ΔCopy(); }

internal static T /*v*/ named⁔<T>(/*this*/ ref cell<T> c)
    where T : /* Quad */ IArray<byte>, new()
{
    T v = builtin.ArrayZero<T, byte>(4);

    return v;
}

internal static T missed⁔<T>(/*this*/ ref cell<T> c)
    where T : /* Quad */ IArray<byte>, new()
{
    var m = new map<nint, T>{};
    return m[1, () => builtin.ArrayZero<T, byte>(4)].ΔCopy();
}

internal static T lit⁔<T>(/*this*/ ref cell<T> c)
    where T : /* Quad */ IArray<byte>, new()
{ return builtin.ArrayToType<T, byte>(new byte[]{}.array(4)); }

partial struct addr /*[4]byte*/;

/*[2][3]*/ partial struct square /*[2]array<nint>*/;

internal static void chans<T>()
    where T : /* Quad */ IArray<byte>, new()
{
    var c = new channel<T>(1, ChanCargo.Of(null, new nint[] { 4 }));
    var r = c.AsRecvOnly();
    var d = new channel<array<T>>(1, ChanCargo.Of(null, new nint[] { 2, 4 }));
    close(d);
    fmt.Printf("%T %T %T %v\n"u8, c, r.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, new nint[] { 4 })), d, ᐸꟷ(d));
    close(c);
    var (v, ok) = ᐸꟷ(r, ꟷ);
    fmt.Println(v, ok);
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var w): {
        fmt.Printf("%T %v\n"u8, w.ΔCopy(), w);
        break;
    }}
    foreach (var x in c) {
        fmt.Println(x);
    }
}

internal static void tildeArms() {
    @try("declared", [GoFunc("tildeArms.func1")] () => declared<tildeArms_Q, ᴀ4>());
    @try("named", [GoFunc("tildeArms.func2")] () => {
        var (v, _) = named<tildeArms_Q, ᴀ4>();
        return v.Clone();
    });
    @try("newOf", [GoFunc("tildeArms.func3")] () => newOf<tildeArms_Q, ᴀ4>());
    @try("missed", [GoFunc("tildeArms.func4")] () => missed<tildeArms_Q, ᴀ4>(GoReflect.WithMapElemDims(new map<@string, tildeArms_Q>{}, 4)));
    @try("missedOK", [GoFunc("tildeArms.func5")] () => {
        var (v, _) = missedOK<tildeArms_Q, ᴀ4>(GoReflect.WithMapElemDims(new map<@string, tildeArms_Q>{}, 4));
        return v.Clone();
    });
    @try("missedNil", [GoFunc("tildeArms.func6")] () => missed<tildeArms_Q, ᴀ4>(default));
    @try("closed", [GoFunc("tildeArms.func7")] () => closed<tildeArms_Q>());
    @try("asserted", [GoFunc("tildeArms.func8")] () => asserted<tildeArms_Q, ᴀ4>((nint)1));
    @try("made", [GoFunc("tildeArms.func9")] () => (made<tildeArms_Q, ᴀ4>()).OrTypedNil(4L));
    @try("grown", [GoFunc("tildeArms.func10")] () => (grown<tildeArms_Q, ᴀ4>()).OrTypedNil(4L));
    @try("array", [GoFunc("tildeArms.func11")] () => Δarray<tildeArms_Q, ᴀ4>());
    @try("literal", [GoFunc("tildeArms.func12")] () => literal<tildeArms_Q>());
    @try("empty", [GoFunc("tildeArms.func13")] () => empty<tildeArms_Q>());
    @try("declaredCell", [GoFunc("tildeArms.func14")] () => declaredCell<tildeArms_Q>());
    @try("newCell", [GoFunc("tildeArms.func15")] () => newCell<tildeArms_Q>().Value.ΔClone());
    @try("ptrLiteral", [GoFunc("tildeArms.func16")] () => ptrLiteral<tildeArms_Q>().Value.ΔClone());
    @try("madeCells", [GoFunc("tildeArms.func17")] () => madeCells<tildeArms_Q>());
    @try("missedCell", [GoFunc("tildeArms.func18")] () => missedCell<tildeArms_Q>(new map<nint, cell<tildeArms_Q>>{}));
    @try("inDeep", [GoFunc("tildeArms.func19")] () => {
        var d = inDeep<tildeArms_Q>();
        return fmt.Sprint(d.c, d.a, d.p == nil);
    });
    @try("deepLit", [GoFunc("tildeArms.func20")] () => {
        var d = deepLit<tildeArms_Q>();
        return fmt.Sprint(d.c, d.a);
    });
    @try("embedded", [GoFunc("tildeArms.func21")] () => embedded<tildeArms_Q>());
    @try("local", [GoFunc("tildeArms.func22")] () => local<tildeArms_Q>());
    @try("anon", [GoFunc("tildeArms.func23")] () => anon<tildeArms_Q>());
    @try("arrOfCells", [GoFunc("tildeArms.func24")] () => arrOfCells<tildeArms_Q>());
    @try("sliceLit", [GoFunc("tildeArms.func25")] () => (sliceLit<tildeArms_Q, ᴀ4>()).OrTypedNil(4L));
    @try("cleared", [GoFunc("tildeArms.func26")] () => (cleared(array<byte>([1, 2, 3, 4]))).OrTypedNil(4L));
    @try("nestedZero", [GoFunc("tildeArms.func27")] () => nestedZero<array<array<nint>>, ᴀ2_3>());
    @try("nestedCell", [GoFunc("tildeArms.func28")] () => nestedCell<array<array<nint>>>());
    @try("outside declared", [GoFunc("tildeArms.func29")] () => {
        cell<tildeArms_Q> c = new();
        return c.ΔClone();
    });
    @try("outside literal", [GoFunc("tildeArms.func30")] () => new cell<tildeArms_Q>(n: 2));
    @try("outside get", [GoFunc("tildeArms.func31")] () => new cell<tildeArms_Q>(n: 2).get());
    @try("outside new", [GoFunc("tildeArms.func32")] () => @new<cell<tildeArms_Q>>().Value);
    @try("outside make", [GoFunc("tildeArms.func33")] () => new slice<cell<tildeArms_Q>>(1, () => new()));
    @try("outside map", [GoFunc("tildeArms.func34")] () => new map<nint, cell<tildeArms_Q>>{}[1].ΔClone());
    @try("outside emb", [GoFunc("tildeArms.func35")] () => new emb<tildeArms_Q>());
    @try("outside deep", [GoFunc("tildeArms.func36")] () => {
        var d = new deep<tildeArms_Q>();
        return fmt.Sprint(d.c, d.a);
    });
    @try("reset", [GoFunc("tildeArms.func37")] () => (Ꮡ(new cell<tildeArms_Q>())).reset());
    @try("method named", [GoFunc("tildeArms.func38")] () => (Ꮡ(new cell<tildeArms_Q>())).named());
    @try("method missed", [GoFunc("tildeArms.func39")] () => (Ꮡ(new cell<tildeArms_Q>())).missed());
    @try("method lit", [GoFunc("tildeArms.func40")] () => (Ꮡ(new cell<tildeArms_Q>())).lit());
    @try("index", [GoFunc("tildeArms.func41")] () => {
        var c = new cell<tildeArms_Q>();
        c.v[2] = 7;
        return c.ΔClone();
    });
    namedArgs();
    chans<tildeArms_Q>();
    chans<addr>();
}

internal static void namedArgs() {
    @try("declared", [GoFunc("namedArgs.func1")] () => declared<namedArgs_Q, ᴀnone>());
    @try("named", [GoFunc("namedArgs.func2")] () => {
        var (v, _) = named<namedArgs_Q, ᴀnone>();
        return v.Clone();
    });
    @try("newOf", [GoFunc("namedArgs.func3")] () => newOf<namedArgs_Q, ᴀnone>());
    @try("missed", [GoFunc("namedArgs.func4")] () => missed<namedArgs_Q, ᴀnone>(GoReflect.WithMapElemDims(new map<@string, namedArgs_Q>{}, 4)));
    @try("missedOK", [GoFunc("namedArgs.func5")] () => {
        var (v, _) = missedOK<namedArgs_Q, ᴀnone>(GoReflect.WithMapElemDims(new map<@string, namedArgs_Q>{}, 4));
        return v.Clone();
    });
    @try("missedNil", [GoFunc("namedArgs.func6")] () => missed<namedArgs_Q, ᴀnone>(default));
    @try("closed", [GoFunc("namedArgs.func7")] () => closed<namedArgs_Q>());
    @try("asserted", [GoFunc("namedArgs.func8")] () => asserted<namedArgs_Q, ᴀnone>((nint)1));
    @try("made", [GoFunc("namedArgs.func9")] () => made<namedArgs_Q, ᴀnone>());
    @try("grown", [GoFunc("namedArgs.func10")] () => grown<namedArgs_Q, ᴀnone>());
    @try("array", [GoFunc("namedArgs.func11")] () => Δarray<namedArgs_Q, ᴀnone>());
    @try("literal", [GoFunc("namedArgs.func12")] () => literal<namedArgs_Q>());
    @try("empty", [GoFunc("namedArgs.func13")] () => empty<namedArgs_Q>());
    @try("declaredCell", [GoFunc("namedArgs.func14")] () => declaredCell<namedArgs_Q>());
    @try("newCell", [GoFunc("namedArgs.func15")] () => newCell<namedArgs_Q>().Value.ΔClone());
    @try("ptrLiteral", [GoFunc("namedArgs.func16")] () => ptrLiteral<namedArgs_Q>().Value.ΔClone());
    @try("madeCells", [GoFunc("namedArgs.func17")] () => madeCells<namedArgs_Q>());
    @try("missedCell", [GoFunc("namedArgs.func18")] () => missedCell<namedArgs_Q>(new map<nint, cell<namedArgs_Q>>{}));
    @try("inDeep", [GoFunc("namedArgs.func19")] () => {
        var d = inDeep<namedArgs_Q>();
        return fmt.Sprint(d.c, d.a, d.p == nil);
    });
    @try("deepLit", [GoFunc("namedArgs.func20")] () => {
        var d = deepLit<namedArgs_Q>();
        return fmt.Sprint(d.c, d.a);
    });
    @try("embedded", [GoFunc("namedArgs.func21")] () => embedded<namedArgs_Q>());
    @try("local", [GoFunc("namedArgs.func22")] () => local<namedArgs_Q>());
    @try("anon", [GoFunc("namedArgs.func23")] () => anon<namedArgs_Q>());
    @try("arrOfCells", [GoFunc("namedArgs.func24")] () => arrOfCells<namedArgs_Q>());
    @try("sliceLit", [GoFunc("namedArgs.func25")] () => sliceLit<namedArgs_Q, ᴀnone>());
    @try("cleared", [GoFunc("namedArgs.func26")] () => cleared(new namedArgs_Q(new byte[]{1, 2, 3, 4}.array())));
    @try("nestedZero", [GoFunc("namedArgs.func27")] () => nestedZero<square, ᴀnone>());
    @try("nestedCell", [GoFunc("namedArgs.func28")] () => nestedCell<square>());
    @try("outside declared", [GoFunc("namedArgs.func29")] () => {
        cell<namedArgs_Q> c = new();
        return c.ΔClone();
    });
    @try("outside literal", [GoFunc("namedArgs.func30")] () => new cell<namedArgs_Q>(n: 2));
    @try("outside get", [GoFunc("namedArgs.func31")] () => new cell<namedArgs_Q>(n: 2).get());
    @try("outside new", [GoFunc("namedArgs.func32")] () => @new<cell<namedArgs_Q>>().Value);
    @try("outside make", [GoFunc("namedArgs.func33")] () => new slice<cell<namedArgs_Q>>(1, () => new()));
    @try("outside map", [GoFunc("namedArgs.func34")] () => new map<nint, cell<namedArgs_Q>>{}[1].ΔClone());
    @try("outside emb", [GoFunc("namedArgs.func35")] () => new emb<namedArgs_Q>());
    @try("outside deep", [GoFunc("namedArgs.func36")] () => {
        var d = new deep<namedArgs_Q>();
        return fmt.Sprint(d.c, d.a);
    });
    @try("reset", [GoFunc("namedArgs.func37")] () => (Ꮡ(new cell<namedArgs_Q>())).reset());
    @try("method named", [GoFunc("namedArgs.func38")] () => (Ꮡ(new cell<namedArgs_Q>())).named());
    @try("method missed", [GoFunc("namedArgs.func39")] () => (Ꮡ(new cell<namedArgs_Q>())).missed());
    @try("method lit", [GoFunc("namedArgs.func40")] () => (Ꮡ(new cell<namedArgs_Q>())).lit());
    @try("index", [GoFunc("namedArgs.func41")] () => {
        var c = new cell<namedArgs_Q>();
        c.v[2] = 7;
        return c.ΔClone();
    });
}

} // end main_package
