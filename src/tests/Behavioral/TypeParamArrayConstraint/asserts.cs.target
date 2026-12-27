namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct asker<T>
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    internal T v = builtin.ArrayZero<T, byte>(4);
}

internal static (T, bool) as⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    var (v, ok) = x._<T>(ᐧ, 4);
    return (v.ΔCopy(), ok);
}

internal static (T v, bool ok) assigned⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    T v = builtin.ArrayZero<T, byte>(4);
    bool ok = default;

    (var vᴛ1, ok) = x._<T>(ᐧ, 4);
    global::go.golib.GoValueAssign.CopyInto(ref v, vᴛ1);
    return (v, ok);
}

internal static (T r, any err) must⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new() { T r = builtin.ArrayZero<T, byte>(4); any err = default; GoFrame ᒐ = default; try
{
    defer([GoFunc("asker[...].must.func1")] () => {
        err = recover() != nil;
    }, ref ᒐ);
    global::go.golib.GoValueAssign.CopyInto(ref r, x._<T>(4));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r, err); }

internal static @string sw⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    switch (x.type()) {
    case {} Δv when Δv._<T>(out var v, 4): {
        v = v.ΔCopy();
        return fmt.Sprint("T", v);
    }
    case {} Δv when Δv._<slice<T>>(out var v, 4): {
        return fmt.Sprint("slice", v);
    }
    case {} Δv when Δv._<array<T>>(out var v, 2, 4): {
        v = v.Clone();
        return fmt.Sprint("two", v.Clone());
    }
    case {} Δv when Δv._<map<T, nint>>(out var v, keyDims: [4]): {
        return fmt.Sprint("map", v);
    }
    case {} Δv when Δv._<ж<T>>(out var v, 4): {
        return fmt.Sprint("ptr", v.ValueSlot.ΔCopy());
    }
    case array<byte> v when v.Length == 8: {
        return "eight";
    }}
    return "none";
}

internal static (nint, bool) slices⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    var (v, ok) = x._<slice<T>>(ᐧ, 4);
    return (len(v), ok);
}

internal static (/*[2]*/ array<T>, bool) twos⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    var (v, ok) = x._<array<T>>(ᐧ, 2, 4);
    return (v.Clone(), ok);
}

internal static bool maps⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    var (_, ok) = x._<map<T, nint>>(ᐧ, keyDims: [4]);
    return ok;
}

internal static bool chans⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    var (_, ok) = x._ᶜʰ<channel<T>>(ᐧ, [GoChanDir.Both], dims: [4]);
    return ok;
}

internal static bool ptrs⁔<T>(/*this*/ asker<T> c, any x)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    var (_, ok) = x._<ж<T>>(ᐧ, 4);
    return ok;
}

public static (T, bool) Asked<T, Tᴀ>(any x)
    where T : /* interface{[4]byte} */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    var (v, ok) = x._<T>(ᐧ, Tᴀ.Dims);
    return (v.ΔCopy(), ok);
}

private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

public static @string AskedIf<T, Tᴀ>(any x)
    where T : /* interface{[4]byte} */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    var (v, ok) = x._<T>(ᐧ, Tᴀ.Dims); if (ok) {
        return fmt.Sprint("yes", (v.ΔCopy()).OrTypedNilOf());
    } else {
        return fmt.Sprint("no", (v.ΔCopy()).OrTypedNilOf(), len(v));
    }
}

internal static void askAll<T>(@string label)
    where T : /* interface{~[4]byte} */ IArray<byte>, new()
{
    asker<T> c = new();
    var xs = slice<any>([default, (nint)1, array<byte>(4, [1]), new addr(new byte[]{2}.array(4)), array<byte>(8, [3]), array<byte>(2, [4]), GoReflect.WithElemDims(new array<byte>[]{array<byte>(4, [5])}.slice(), 4), GoReflect.WithElemDims(new addr[]{new byte[]{6}.array(4)}.slice(), 4), GoReflect.WithElemDims(new array<byte>[]{array<byte>(8, [7])}.slice(), 8), new array<byte>[]{array<byte>(4, [8])}.array(2, () => new(4)), new addr[]{new byte[]{9}.array(4)}.array(2), new array<byte>[]{}.array(2, () => new(8)),
        GoReflect.WithMapKeyDims(new map<array<byte>, nint>{[array<byte>(4, [1])] = 1}, 4), GoReflect.WithMapKeyDims(new map<addr, nint>{[new byte[]{1}.array(4)] = 2}, 4), GoReflect.WithMapKeyDims(new map<array<byte>, nint>{}, 8), Ꮡ(new array<byte>(4)), @new<addr>(), Ꮡ(new array<byte>(8)), new channel<array<byte>>(0, ChanCargo.Of(null, new nint[] { 4 })), new channel<addr>(0, ChanCargo.Of(null, new nint[] { 4 })), new channel<array<byte>>(0, ChanCargo.Of(null, new nint[] { 8 })), GoReflect.WithElemDims(new array<byte>[]{}.slice(), 4), slice<addr>(default), GoReflect.WithElemDims(new array<byte>[]{}.slice(), 8)]);
    foreach (var (i, x) in range(xs)) {
        var (v, ok) = c.@as(x);
        var (w, ok2) = c.assigned(x);
        var (m, bad) = c.must(x);
        var (n, ok3) = c.slices(x);
        var (t, ok4) = c.twos(x);
        fmt.Println(label, i, v, ok, w, ok2, m, bad, c.sw(x), n, ok3, t.Clone(), ok4, c.maps(x), c.ptrs(x));
        if (i > 17) {
            fmt.Println(c.chans(x));
        }
    }
}

internal static void assertArms() {
    askAll<array<byte>>("array");
    askAll<addr>("named");
    var (ᴛ1, ᴛ2) = Asked<array<byte>, ᴀ4>((nint)1);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = Asked<array<byte>, ᴀ4>(array<byte>(8, [1]));
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(AskedIf<array<byte>, ᴀ4>(array<byte>(8, [1])), AskedIf<array<byte>, ᴀ4>(array<byte>(4, [1])));
}

} // end main_package
