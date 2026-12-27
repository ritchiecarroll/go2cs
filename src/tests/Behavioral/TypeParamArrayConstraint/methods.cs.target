namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface four<ΔT> {
    //  Type constraints: ~[4]byte
    // Derived operators: none
}

partial struct store<T>
    where T : /* four */ IArray<byte>, new()
{
    internal T v = builtin.ArrayZero<T, byte>(4);
}

internal static T Asserted<T>(this ref store<T> c, any x)
    where T : /* four */ IArray<byte>, new()
{
    var (v, _) = x._<T>(ᐧ, 4);
    return v.ΔCopy();
}

internal static (T v, bool ok) AssertedOK<T>(this ref store<T> c, any x)
    where T : /* four */ IArray<byte>, new()
{
    T v = builtin.ArrayZero<T, byte>(4);
    bool ok = default;

    (var vᴛ1, ok) = x._<T>(ᐧ, 4);
    global::go.golib.GoValueAssign.CopyInto(ref v, vᴛ1);
    return (v, ok);
}

internal static slice<T> Made<T>(this ref store<T> c)
    where T : /* four */ IArray<byte>, new()
{ return new slice<T>(2, () => builtin.ArrayZero<T, byte>(4)); }

internal static slice<T> Grown<T>(this ref store<T> c)
    where T : /* four */ IArray<byte>, new()
{
    slice<T> s = default;
    s = appendꓸꓸꓸ(s, new slice<T>(2, () => builtin.ArrayZero<T, byte>(4)));
    return s[..2];
}

internal static /*[2]*/ array<T> Array<T>(this ref store<T> c)
    where T : /* four */ IArray<byte>, new()
{
    array<T> a = new(2, () => builtin.ArrayZero<T, byte>(4));
    return a.Clone();
}

internal static T Closed<T>(this ref store<T> c)
    where T : /* four */ IArray<byte>, new()
{
    var d = new channel<T>(0, ChanCargo.Of(null, new nint[] { 4 }));
    close(d);
    return ᐸꟷ(d);
}

internal static ж<T> New<T>(this ref store<T> c)
    where T : /* four */ IArray<byte>, new()
{ return Ꮡ(builtin.ArrayZero<T, byte>(4)); }

internal static T /*r*/ Switch<T>(this ref store<T> c, any x)
    where T : /* four */ IArray<byte>, new()
{
    T r = builtin.ArrayZero<T, byte>(4);

    switch (x.type()) {
    case {} Δv when Δv._<T>(out var v, 4): {
        v = v.ΔCopy();
        return v;
    }
    case null: {
        T z = builtin.ArrayZero<T, byte>(4);
        return z;
    }}
    return r;
}

internal static void storeAll<T, Tᴀ>(@string label)
    where T : /* four */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    var c = Ꮡ(new store<T>());
    var (v, ok) = c.AssertedOK((@string)"x");
    var evalᴛ1 = c.Asserted((nint)1);
    var evalᴛ2 = c.Made();
    var evalᴛ3 = c.Grown();
    var evalᴛ4 = c.Array();
    var evalᴛ5 = c.Closed();
    var evalᴛ6 = c.New();
    var evalᴛ7 = c.Switch(default);
    var evalᴛ8 = c.Switch((nint)3);
    var evalᴛ9 = c.New();
    var evalᴛ10 = c.Switch(evalᴛ9.ValueSlot.ΔCopy());
    fmt.Println(label, evalᴛ1, v, ok, evalᴛ2, evalᴛ3, evalᴛ4, evalᴛ5, evalᴛ6.ValueSlot.ΔCopy(), evalᴛ7, evalᴛ8, evalᴛ10);
    [GoFunc("storeAll[...].func1")] (T, error) f() {
        T z = GoArrayZero.Of<T, Tᴀ>();
        return (z, default);
    }
    var (g, _) = f();
    [GoFunc("storeAll[...].func2")] nint h(params variadic<T> tsʗp) {
        var ts = tsʗp.sslice();
        return len(ts);
    }
    array<T> arr = new(3, () => GoArrayZero.Of<T, Tᴀ>());
    arr[1][2] = 5;
    var m = GoReflect.WithMapElemDims(new map<@string, array<T>>{}, 2);
    fmt.Println(g.ΔCopy(), h(), arr.Clone(), m["q", () => new array<T>(2, () => GoArrayZero.Of<T, Tᴀ>())].Clone(), len(m["q", () => new array<T>(2, () => GoArrayZero.Of<T, Tᴀ>())][1]));
    var s = new slice<T>(1, () => GoArrayZero.Of<T, Tᴀ>(), 4);
    s = s[..3];
    s = append(s, g.ΔCopy());
    fmt.Println(s, AreEqual(((any)g.ΔCopy()), ((any)(GoArrayZero.New<T, Tᴀ>().ValueSlot))), AreEqual(g, s[2]));
}

public static (T, slice<T>, map<nint, T>) Declared<T, Tᴀ>()
    where T : /* four */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    T v = GoArrayZero.Of<T, Tᴀ>();
    return (v, new slice<T>(1, () => GoArrayZero.Of<T, Tᴀ>()), default);
}

public static T Missed<T, Tᴀ>(map<nint, T> m)
    where T : /* four */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{ return m[0, () => GoArrayZero.Of<T, Tᴀ>()].ΔCopy(); }

internal static void methodArms() {
    storeAll<array<byte>, ᴀ4>("array");
    storeAll<addr, ᴀnone>("named");
    var (ᴛ1, ᴛ2, ᴛ3) = Declared<array<byte>, ᴀ4>();
    fmt.Println(ᴛ1, ᴛ2.OrTypedNil(4L), ᴛ3.OrTypedNil(4L));
    var (ᴛ4, ᴛ5, ᴛ6) = Declared<addr, ᴀnone>();
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    fmt.Println(Missed<array<byte>, ᴀ4>(GoReflect.WithMapElemDims(new map<nint, array<byte>>{}, 4)), Missed<addr, ᴀnone>(default));
}

} // end main_package
