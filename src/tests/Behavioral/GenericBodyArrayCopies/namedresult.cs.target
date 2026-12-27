namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (P res, nint first) resultElem<P, Pᴀ>(P x)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    P res = GoArrayZero.Of<P, Pᴀ>();
    nint first = default;
    x = x.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref res, x);
    var v = res.ΔCopy();
    v[0] = 9;
    first = v[0];
    return (res, first);
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }

internal static P /*res*/ resultWhole<P, Pᴀ>(P x, P y)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    P res = GoArrayZero.Of<P, Pᴀ>();
    x = x.ΔCopy();
    y = y.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref res, x);
    var v = res.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref v, y);
    _ = v;
    return res;
}

internal static P /*res*/ resultRecovered<P>(P x)
    where P : /* triple */ IArray<nint>, new() { P res = builtin.ArrayZero<P, nint>(3); GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer([GoFunc("resultRecovered[...].func1")] () => {
        recover();
    }, ref ᒐ);
    global::go.golib.GoValueAssign.CopyInto(ref res, x);
    var v = res.ΔCopy();
    v[0] = 9;
    throw panic(v[0]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return res; }

internal static (P res, any box) resultBoxed<P>(P x, P y)
    where P : /* triple */ IArray<nint>, new()
{
    P res = builtin.ArrayZero<P, nint>(3);
    any box = default;
    x = x.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref res, x);
    box = res.ΔCopy();
    if (x[0] > 0) {
        res[1] = 8;
    }
    return (res, box);
}

internal static P /*res*/ resultReturned<P>(P x)
    where P : /* triple */ IArray<nint>, new()
{
    P res = builtin.ArrayZero<P, nint>(3);
    x = x.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref res, x);
    var v = res.ΔCopy();
    v[0] = 9;
    return v;
}

internal static P resultLiteral<P>(P x)
    where P : /* triple */ IArray<nint>, new()
{
    x = x.ΔCopy();

    return func([GoFunc("resultLiteral[...].func1")] P () => {
        P res = builtin.ArrayZero<P, nint>(3);
        global::go.golib.GoValueAssign.CopyInto(ref res, x);
        var v = res.ΔCopy();
        v[0] = 9;
        return res;
    })();
}

internal static bunch<E> /*res*/ resultStruct<E>(bunch<E> x, E e) {
    bunch<E> res = default!;
    x = x.ΔClone();

    res.AssignFrom(x);
    var v = res.ΔClone();
    v.a[0] = e.ΔCopy();
    return res;
}

internal static tray<P> /*res*/ resultHolder<P>(tray<P> x)
    where P : /* triple */ IArray<nint>, new()
{
    tray<P> res = new();
    x = x.ΔClone();

    res.AssignFrom(x);
    var v = res.ΔClone();
    v.v[0] = 9;
    return res;
}

internal static partial P /*res*/ resultSwap<P>(P x, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    P res = builtin.ArrayZero<P, nint>(3);
    x = x.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref res, x);
    var o = mk();
    (var oᴛ1, var resᴛ1) = (res.ΔCopy(), o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref res, resᴛ1);
    return res;
}

internal static void namedResults() {
    var (ᴛ1, ᴛ2) = resultElem<array<nint>, ᴀ3>(array<nint>([1, 2, 3]));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = resultElem<trio, ᴀnone>(new trio(new nint[]{1, 2, 3}.array()));
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(resultWhole<trio, ᴀnone>(new trio(new nint[]{1}.array(3)), new trio(new nint[]{2}.array(3))), resultWhole<array<nint>, ᴀ3>(array<nint>(3, [1]), array<nint>(3, [2])));
    fmt.Println(resultRecovered(new trio(new nint[]{1, 2, 3}.array())));
    var (ᴛ5, ᴛ6) = resultBoxed(new trio(new nint[]{1, 2, 3}.array()), new trio(new nint[]{4}.array(3)));
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(resultReturned(new trio(new nint[]{1, 2, 3}.array())));
    fmt.Println(resultLiteral(new trio(new nint[]{1, 2, 3}.array())));
    fmt.Println(resultStruct<@string>(new bunch<@string>(a: array<@string>(3, ["a", "b"])), (@string)"z"));
    fmt.Println(resultHolder<trio>(new tray<trio>(v: new trio(new nint[]{1, 2, 3}.array()), n: 4)));
    fmt.Println(resultSwap(new trio(new nint[]{1, 2, 3}.array()), [GoFunc("namedResults.func1")] trio () => new trio(new nint[]{5}.array(3))));
}

} // end main_package
