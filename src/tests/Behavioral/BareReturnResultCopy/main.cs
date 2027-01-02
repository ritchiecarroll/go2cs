namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct pair /*[2]nint*/;

partial struct box {
    internal @string name;
    internal array<nint> a = new(2);
}

partial struct outer {
    internal box @in;
}

internal static ж<pair> keptPair = ж<pair>.NilBoxOfDims(2L);

internal static void keep(this ж<pair> Ꮡp) { keptPair = Ꮡp; }
internal static nint first(this ref pair p) { return p.Value[0]; }

internal static ж<array<nint>> keptArray = ж<array<nint>>.NilBoxOfDims(2L);

internal static (/*[2]*/ array<nint> r, /*[2]*/ ж<array<nint>> p) address(/*[2]*/ array<nint> t) {
    ref var r = ref heap(new array<nint>(2), out var Ꮡr);
    ж<array<nint>> p = ж<array<nint>>.NilBoxOfDims(2L);
    t = t.Clone();

    r.Assign(t);
    p = Ꮡr;
    return (r.Clone(), p);
}

internal static (/*[2]*/ array<nint> r, slice<nint> s) sliced(/*[2]*/ array<nint> t) {
    array<nint> r = new(2);
    slice<nint> s = default;
    t = t.Clone();

    r.Assign(t);
    s = r[..];
    return (r.Clone(), s);
}

internal static (/*[2]*/ array<nint> r, ж<nint> e) element(/*[2]*/ array<nint> t) {
    ref var r = ref heap(new array<nint>(2), out var Ꮡr);
    ж<nint> e = default;
    t = t.Clone();

    r.Assign(t);
    e = Ꮡr.at<nint>(0);
    return (r.Clone(), e);
}

internal static (/*[2]*/ array<nint> r, Action<nint> set) closure(/*[2]*/ array<nint> t) {
    array<nint> r = new(2);
    Action<nint> set = default;
    t = t.Clone();

    r.Assign(t);
    set = [GoFunc("closure.func1")] (nint v) => {
        r[0] = v;
    };
    return (r.Clone(), set);
}

internal static (/*[2]*/ array<nint> r, Func<nint> get) reader(/*[2]*/ array<nint> t) {
    array<nint> r = new(2);
    Func<nint> get = default;
    t = t.Clone();

    r.Assign(t);
    var rʗ1 = r;
    get = [GoFunc("reader.func1")] () => rʗ1[0];
    return (r.Clone(), get);
}

internal static /*[2]*/ array<nint> /*r*/ global(/*[2]*/ array<nint> t) {
    ref var r = ref heap(new array<nint>(2), out var Ꮡr);
    t = t.Clone();

    r.Assign(t);
    keptArray = Ꮡr;
    return r.Clone();
}

internal static pair /*r*/ method(pair t) {
    ref var r = ref heap(new pair(), out var Ꮡr);
    t = t.Clone();

    r.Assign(t);
    Ꮡr.keep();
    return r.Clone();
}

internal static (pair r, Func<nint> f) methodValue(pair t) {
    ref var r = ref heap(new pair(), out var Ꮡr);
    Func<nint> f = default;
    t = t.Clone();

    r.Assign(t);
    f = Ꮡr.first;
    return (r.Clone(), f);
}

internal static (box r, ж<box> p) structAddress(/*[2]*/ array<nint> t) {
    ref var r = ref heap(new box(), out var Ꮡr);
    ж<box> p = default;
    t = t.Clone();

    r.a.Assign(t);
    p = Ꮡr;
    return (r.ΔClone(), p);
}

internal static (box r, /*[2]*/ ж<array<nint>> p) fieldAddress(/*[2]*/ array<nint> t) {
    ref var r = ref heap(new box(), out var Ꮡr);
    ж<array<nint>> p = ж<array<nint>>.NilBoxOfDims(2L);
    t = t.Clone();

    r.a.Assign(t);
    p = Ꮡr.Ꮡa;
    return (r.ΔClone(), p);
}

internal static (outer r, slice<nint> s) fieldSlice(/*[2]*/ array<nint> t) {
    outer r = new();
    slice<nint> s = default;
    t = t.Clone();

    r.@in.a.Assign(t);
    s = r.@in.a[..];
    return (r.ΔClone(), s);
}

internal static (/*[2][2]*/ array<array<nint>> r, /*[2]*/ ж<array<nint>> p) nested(/*[2]*/ array<nint> t) {
    ref var r = ref heap(new array<array<nint>>(2, () => new(2)), out var Ꮡr);
    ж<array<nint>> p = ж<array<nint>>.NilBoxOfDims(2L);
    t = t.Clone();

    r[1].Assign(t);
    p = Ꮡr.at<array<nint>>(1);
    return (r.Clone(), p);
}

internal static (/*[2]*/ array<nint> r, /*[2]*/ ж<array<nint>> p) deferred(/*[2]*/ array<nint> t) { heap(new array<nint>(2), out var Ꮡr); ж<array<nint>> p = ж<array<nint>>.NilBoxOfDims(2L); GoFrame ᒐ = default; try {
    t = t.Clone();
    ref var r = ref Ꮡr.Value;

    defer([GoFunc("deferred.func1")] () => {
        Ꮡr.Value[1]++;
    }, ref ᒐ);
    r.Assign(t);
    p = Ꮡr;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡr.Value.Clone(), p); }

internal static /*[2]*/ array<nint> /*r*/ deferredValue(/*[2]*/ array<nint> t) { heap(new array<nint>(2), out var Ꮡr); GoFrame ᒐ = default; try {
    t = t.Clone();
    ref var r = ref Ꮡr.Value;

    defer([GoFunc("deferredValue.func1")] () => {
        Ꮡr.Value[1]++;
    }, ref ᒐ);
    keptArray = Ꮡr;
    r.Assign(t);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡr.Value.Clone(); }

internal static (/*[2]*/ array<nint> r, slice<nint> s) deferredNames(/*[2]*/ array<nint> t) { array<nint> r = new(2); slice<nint> s = default; GoFrame ᒐ = default; try {
    t = t.Clone();

    defer([GoFunc("deferredNames.func1")] () => {
        r[1]++;
    }, ref ᒐ);
    r.Assign(t);
    s = r[..];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r.Clone(), s); }

internal static (/*[2]*/ array<nint> r, /*[2]*/ ж<array<nint>> p) recovered(/*[2]*/ array<nint> t) { heap(new array<nint>(2), out var Ꮡr); ж<array<nint>> p = ж<array<nint>>.NilBoxOfDims(2L); GoFrame ᒐ = default; try {
    t = t.Clone();
    ref var r = ref Ꮡr.Value;

    defer([GoFunc("recovered.func1")] () => {
        recover();
    }, ref ᒐ);
    r.Assign(t);
    p = Ꮡr;
    throw panic("stop");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡr.Value.Clone(), p); }

internal static (T r, ж<T> p) generic<T, Tᴀ>(T t)
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    ref var r = ref heap(GoArrayZero.Of<T, Tᴀ>(), out var Ꮡr);
    ж<T> p = default;

    assign(ref r, t);
    p = Ꮡr;
    return (r.ΔCopy(), p);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static (T r, Action<T> set) genericClosure<T, Tᴀ>(T t)
    where Tᴀ : IGoArrayDims
{
    T r = GoArrayZero.Of<T, Tᴀ>();
    Action<T> set = default;
    t = t.ΔCopy();

    r = t.ΔCopy();
    set = [GoFunc("genericClosure[...].func1")] (T v) => {
        v = v.ΔCopy();
        r = v.ΔCopy();
    };
    return (r.ΔCopy(), set);
}

internal static (T r, ж<T> p) genericDeferred<T, Tᴀ>(T t)
    where Tᴀ : IGoArrayDims { heap(GoArrayZero.Of<T, Tᴀ>(), out var Ꮡr); ж<T> p = default; GoFrame ᒐ = default; try
{
    t = t.ΔCopy();
    ref var r = ref Ꮡr.ValueSlot;

    defer([GoFunc("genericDeferred[...].func1")] () => {
    }, ref ᒐ);
    assign(ref r, t);
    p = Ꮡr;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡr.ValueSlot.ΔCopy(), p); }

internal static (T r, slice<nint> s) genericSliced<T, Tᴀ>(T t)
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    T r = GoArrayZero.Of<T, Tᴀ>();
    slice<nint> s = default;
    t = t.ΔCopy();

    assign(ref r, t);
    s = r[..];
    return (r.ΔCopy(), s);
}

internal static (T, slice<nint>) genericExplicit<T>(T t)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    t = t.ΔCopy();

    var s = t[..];
    return (t.ΔCopy(), s);
}

internal static (/*[2]*/ array<nint> r, slice<nint> s) deferredSlice(/*[2]*/ array<nint> t) { array<nint> r = new(2); slice<nint> s = default; GoFrame ᒐ = default; try {
    t = t.Clone();

    defer([GoFunc("deferredSlice.func1")] () => {
        s = r[..];
    }, ref ᒐ);
    r.Assign(t);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r.Clone(), s); }

internal static (/*[2]*/ array<nint> r, /*[2]*/ ж<array<nint>> p) ranged(/*[2]*/ array<nint> t) {
    ref var r = ref heap(new array<nint>(2), out var Ꮡr);
    ж<array<nint>> p = ж<array<nint>>.NilBoxOfDims(2L);
    t = t.Clone();

    var tʗ1 = t;
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var iᴛ1 in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("ranged.func1")] ([GoSigDims("func([2])")] Func<array<nint>, bool> yield) => {
        yield(tʗ1);
    }, loopᴛ1)) {
        var v = iᴛ1.Clone();
        r.Assign(v);
        p = Ꮡr;
        return (r.Clone(), p);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    return (r.Clone(), p);
}

internal static /*[2]*/ array<nint> /*r*/ filled(slice<nint> b) {
    array<nint> r = new(2);

    copy(r[..], b);
    func([GoFunc("filled.func1")] () => {
        r[1]++;
    })();
    return r;
}

internal static (/*[2]*/ array<nint> r, bool ok) plain(/*[2]*/ array<nint> t) {
    array<nint> r = new(2);
    bool ok = default;
    t = t.Clone();

    r.Assign(t);
    r[1]++;
    ok = r[0] > 0;
    return (r, ok);
}

internal static (/*[2]*/ array<nint> r, error err) plainDeferred(/*[2]*/ array<nint> t) { array<nint> r = new(2); error err = default; GoFrame ᒐ = default; try {
    t = t.Clone();

    defer([GoFunc("plainDeferred.func1")] () => {
        err = default;
    }, ref ᒐ);
    r.Assign(t);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r, err); }

internal static partial void main() {
    var t = array<nint>([1, 2]);

    {
        var (r, p) = address(t);
        p.Value[0] = 9;
        fmt.Println("address", r, p.Value);
    }

    {
        var (r, s) = sliced(t);
        s[0] = 9;
        fmt.Println("sliced", r, s);
    }

    {
        var (r, e) = element(t);
        e.Value = 9;
        fmt.Println("element", r, e.Value);
    }

    {
        var (r, set) = closure(t);
        set(9);
        fmt.Println("closure", r);
    }

    {
        var (r, get) = reader(t);
        r[0] = 9;
        fmt.Println("reader", r.Clone(), get());
    }

    {
        var r = global(t);
        r[0] = 9;
        fmt.Println("global", r, keptArray.Value);
    }

    {
        var d = method(new pair(new nint[]{1, 2}.array()));
        d[0] = 9;
        fmt.Println("method", d, keptPair.Value);
    }

    {
        var (d, f) = methodValue(new pair(new nint[]{1, 2}.array()));
        d[0] = 9;
        fmt.Println("method value", d.Clone(), f());
    }

    {
        var (b, bp) = structAddress(t);
        b.a[0] = 9;
        fmt.Println("struct", b.a, bp.a);
    }

    {
        var (b, p) = fieldAddress(t);
        p.Value[0] = 9;
        fmt.Println("field", b.a, p.Value);
    }

    {
        var (o, s) = fieldSlice(t);
        s[0] = 9;
        fmt.Println("field slice", o.@in.a, s);
    }

    {
        var (n, p) = nested(t);
        p.Value[0] = 9;
        fmt.Println("nested", n, p.Value);
    }

    {
        var (r, p) = deferred(t);
        p.Value[0] = 9;
        fmt.Println("deferred", r, p.Value);
    }

    {
        var r = deferredValue(t);
        r[0] = 9;
        fmt.Println("deferred value", r, keptArray.Value);
    }

    {
        var (r, s) = deferredNames(t);
        s[0] = 9;
        fmt.Println("deferred names", r, s);
    }

    {
        var (r, p) = recovered(t);
        p.Value[0] = 9;
        fmt.Println("recovered", r, p.Value);
    }

    {
        var (r, p) = generic<array<nint>, ᴀ2>(t);
        p.Value[0] = 9;
        fmt.Println("generic", r, p.Value);
    }

    {
        var (r, setT) = genericClosure<array<nint>, ᴀ2>(t);
        r[0] = 9;
        var (r2, setT2) = genericClosure<array<nint>, ᴀ2>(r);
        setT(t);
        setT2(t);
        fmt.Println("generic closure", r, r2);
    }

    {
        var (r, p) = genericDeferred<array<nint>, ᴀ2>(t);
        p.Value[0] = 9;
        fmt.Println("generic deferred", r, p.Value);
    }

    {
        var (r, s) = genericSliced<array<nint>, ᴀ2>(t);
        s[0] = 9;
        fmt.Println("generic sliced", r, s);
    }

    {
        var (r, s) = genericExplicit(t);
        s[0] = 9;
        fmt.Println("generic explicit", r, s);
    }

    {
        var (r, s) = deferredSlice(t);
        s[0] = 9;
        fmt.Println("deferred slice", r, s);
    }

    {
        var (r, p) = ranged(t);
        p.Value[0] = 9;
        fmt.Println("ranged", r, p.Value);
    }

    {
        [GoFunc("main.func1")] [return: GoSigDims("func()([2],[2])")] (array<nint> r, ж<array<nint>> p) lit([GoArrayDims(2)] array<nint> tΔ1) {
            ref var rΔ1 = ref heap(new array<nint>(2), out var ᏑrΔ1);
            ж<array<nint>> pΔ1 = ж<array<nint>>.NilBoxOfDims(2L);
            tΔ1 = tΔ1.Clone();
            ᏑrΔ1.Value.Assign(tΔ1);
            pΔ1 = ᏑrΔ1;
            return (rΔ1.Clone(), pΔ1);
        }
        var (r, p) = lit(t);
        p.Value[0] = 9;
        fmt.Println("literal", r, p.Value);
    }

    {
        [GoFunc("main.func2")] [return: GoSigDims("func()([2],[2])")] (array<nint> r, ж<array<nint>> p) litDeferred([GoArrayDims(2)] array<nint> tΔ2) { heap(new array<nint>(2), out var ᏑrΔ1); ж<array<nint>> pΔ1 = ж<array<nint>>.NilBoxOfDims(2L); GoFrame ᒐ = default; try {
            ref var rΔ1 = ref ᏑrΔ1.Value;
            tΔ2 = tΔ2.Clone();
            defer([GoFunc("main.func2.1")] () => {
                ᏑrΔ1.Value[1]++;
            }, ref ᒐ);
            ᏑrΔ1.Value.Assign(tΔ2);
            pΔ1 = ᏑrΔ1;
            goto ᒐdone;
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (ᏑrΔ1.Value.Clone(), pΔ1); }
        var (r, p) = litDeferred(t);
        p.Value[0] = 9;
        fmt.Println("literal deferred", r, p.Value);
    }

    {
        var r = filled(t[..]);
        fmt.Println("filled", r);
    }

    {
        var (r, ok) = plain(t);
        fmt.Println("plain", r, ok);
    }

    {
        var (r, err) = plainDeferred(t);
        fmt.Println("plain deferred", r.Clone(), err);
    }
}

} // end main_package
