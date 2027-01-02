namespace go.FuncConstraintForms;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class several_package {

internal static partial nint overChan<F>(channel<Func<nint>> ch)
    where F : /* ~func() int */ global::System.Delegate
{
    F f = builtin.GoZero<F>();
    nint n = 0;
    foreach (var rangeKey in ch) {
        f = global::go.golib.GoFuncConversion.As<F>(rangeKey);
        n += global::go.golib.GoFuncConversion.As<Func<nint>>(f)();
    }
    return n;
}

internal static partial nint /*n*/ overRecv<F>(/*<-*/channel<F> ch)
    where F : /* ~func() int */ global::System.Delegate
{
    nint n = default;

    Func<nint> f = default;
    foreach (var rangeKey in ch) {
        f = global::go.golib.GoFuncConversion.As<Func<nint>>(rangeKey);
        n += f();
    }
    foreach (var g in ch) {
        n += global::go.golib.GoFuncConversion.As<Func<nint>>(g)();
    }
    return n;
}

partial struct hold<F>
    where F : /* ~func() int */ global::System.Delegate
{
    internal F f;
}

internal static partial nint overField<F>(channel<Func<nint>> ch)
    where F : /* ~func() int */ global::System.Delegate
{
    hold<F> h = default;
    var hs = new slice<F>(1);
    foreach (var rangeKey in ch) {
        h.f = global::go.golib.GoFuncConversion.As<F>(rangeKey);
        break;
    }
    foreach (var rangeKey in ch) {
        hs[0] = global::go.golib.GoFuncConversion.As<F>(rangeKey);
        break;
    }
    return global::go.golib.GoFuncConversion.As<Func<nint>>(h.f)() + global::go.golib.GoFuncConversion.As<Func<nint>>(hs[0])();
}

internal static partial nint /*n*/ overIter<F>(Action<Func<Func<nint>, bool>> seq, Action<Func<nint, Func<nint>, bool>> seq2, /*[2]*/ array<Func<nint>> fs, map<@string, Func<nint>> m)
    where F : /* ~func() int */ global::System.Delegate
{
    nint n = default;
    fs = fs.Clone();

    ref var f = ref heap(builtin.GoZero<F>(), out var Ꮡf);
    // for f = range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overIter[...]-range1")] (Func<nint> pᴛ1) => {
        Ꮡf.ValueSlot = global::go.golib.GoFuncConversion.As<F>(pᴛ1);
        rangeᴛ1.Enter();
        var evalᴛ1 = global::go.golib.GoFuncConversion.As<Func<nint>>(Ꮡf.ValueSlot)();
        n += evalᴛ1;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for _, f = range seq2
    var rangeᴛ2 = new golib.RangeFuncState();
    seq2([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overIter[...]-range2")] (nint _, Func<nint> pᴛ2) => {
        Ꮡf.ValueSlot = global::go.golib.GoFuncConversion.As<F>(pᴛ2);
        rangeᴛ2.Enter();
        var evalᴛ2 = global::go.golib.GoFuncConversion.As<Func<nint>>(Ꮡf.ValueSlot)();
        n += evalᴛ2;
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    foreach (var (_, rangeValue) in range(fs.ΔRangeSnapshot())) {
        f = global::go.golib.GoFuncConversion.As<F>(rangeValue);
        var evalᴛ3 = global::go.golib.GoFuncConversion.As<Func<nint>>(f)();
        n += evalᴛ3;
    }
    foreach (var (_, rangeValue) in m) {
        f = global::go.golib.GoFuncConversion.As<F>(rangeValue);
        var evalᴛ4 = global::go.golib.GoFuncConversion.As<Func<nint>>(f)();
        n += evalᴛ4;
    }
    nint i = default;
    foreach (var (rangeKey, rangeValue) in range(fs.ΔRangeSnapshot())) {
        (i, f) = (rangeKey, global::go.golib.GoFuncConversion.As<F>(rangeValue));
        var evalᴛ5 = global::go.golib.GoFuncConversion.As<Func<nint>>(f)();
        n += i * evalᴛ5;
    }
    return n;
}

internal static void channels() {
    var ch = new channel<Func<nint>>(4);
    ch.ᐸꟷ([GoFunc("channels.func1")] () => 1);
    ch.ᐸꟷ([GoFunc("channels.func2")] () => 2);
    ch.ᐸꟷ([GoFunc("channels.func3")] () => 3);
    ch.ᐸꟷ([GoFunc("channels.func4")] () => 4);
    fmt.Println(overField<Fn>(ch));
    close(ch);
    fmt.Println(overChan<Fn>(ch));
    var c2 = new channel<Fn>(2);
    c2.ᐸꟷ([GoFunc("channels.func5")] () => 5);
    close(c2);
    fmt.Println(overRecv(c2.AsRecvOnly()));
    var oneΔ1 = one(1);
    var oneʗ1 = oneΔ1;

    var oneʗ2 = oneΔ1;
    fmt.Println(overIter<Fn>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("channels.func6")] (Func<Func<nint>, bool> y) => {
        _ = y(oneʗ1) && y(oneʗ1);
    }, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("channels.func7")] (Func<nint, Func<nint>, bool> y) => {
        y(1, oneʗ2);
    }, array<Func<nint>>([oneΔ1, oneΔ1]), new map<@string, Func<nint>>{["a"] = oneΔ1}));
}

} // end several_package
