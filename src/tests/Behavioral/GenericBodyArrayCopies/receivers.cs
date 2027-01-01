namespace go;

using fmt = fmt_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using Δio = io_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct recvDuo /*[2]nint*/;

internal static void show⁔(/*this*/ recvDuo d, @string tag) {
    d = d.Clone();

    fmt.Println(tag, d);
}

internal static void send⁔(/*this*/ recvDuo d, channel/*<-*/<@string> c, channel<bool> w) {
    d = d.Clone();

    ᐸꟷ(w);
    c.ᐸꟷ(fmt.Sprint(d));
}

internal static void join⁔(/*this*/ recvDuo d, ж<strings.Builder> b) {
    d = d.Clone();

    fmt.Fprint(new strings_BuilderжWriter(b), d);
}

internal static slice<@string> recvLog;

internal static @string val⁔(/*this*/ recvDuo d) {
    d = d.Clone();

    var evalᴛ1 = fmt.Sprint("val ", d);
    recvLog = append(recvLog, evalᴛ1);
    return "";
}

internal static void many⁔(/*this*/ recvDuo d, params ꓸꓸꓸstring xsʗp) {
    var xs = xsʗp.slice();
    d = d.Clone();

    var evalᴛ1 = fmt.Sprint("many ", d, xs);
    recvLog = append(recvLog, evalᴛ1);
}

partial struct recvRec {
    internal array<nint> a = new(2);
    internal @string s;
}

internal static void show⁔(/*this*/ recvRec r, @string tag) {
    r = r.ΔClone();

    fmt.Println(tag, r);
}

internal static void send⁔(/*this*/ recvRec r, channel/*<-*/<@string> c, channel<bool> w) {
    r = r.ΔClone();

    ᐸꟷ(w);
    c.ᐸꟷ(fmt.Sprint(r));
}

internal static void join⁔(/*this*/ recvRec r, ж<strings.Builder> b) {
    r = r.ΔClone();

    fmt.Fprint(new strings_BuilderжWriter(b), r);
}

internal static @string val⁔(/*this*/ recvRec r) {
    r = r.ΔClone();

    var evalᴛ1 = fmt.Sprint("val ", r);
    recvLog = append(recvLog, evalᴛ1);
    return "";
}

internal static void many⁔(/*this*/ recvRec r, params ꓸꓸꓸstring xsʗp) {
    var xs = xsʗp.slice();
    r = r.ΔClone();

    var evalᴛ1 = fmt.Sprint("many ", r, xs);
    recvLog = append(recvLog, evalᴛ1);
}

partial interface recvShower {
    @string val();
    void many(params ꓸꓸꓸstring xsʗp);
    void show(@string _);
    void send(channel/*<-*/<@string> _Δp0, channel<bool> _Δp1);
    void join(ж<strings.Builder> _);
}
partial interface recvCoreShower<ΔT> :
    recvShower
{
    //  Type constraints: ~[2]int
    // Derived operators: none
}
partial struct recvKeep<T>
    where T : recvShower
{
    internal T v;
    internal nint n;
}

internal static partial void recvDeferElem<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer(x.ΔCopy().show, (@string)"recvDeferElem", ref ᒐ);
    x[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferInc<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer(x.ΔCopy().show, (@string)"recvDeferInc", ref ᒐ);
    x[1]++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferWhole<T>(T x, T y)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();
    y = y.ΔCopy();

    defer(x.ΔCopy().show, (@string)"recvDeferWhole", ref ᒐ);
    assign(ref x, y);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferField<T>(recvKeep<T> k)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    k = k.ΔClone();

    var kʗ1 = k;
    defer(kʗ1.v.ΔCopy().show, (@string)"recvDeferField", ref ᒐ);
    k.v[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferFieldWhole<T>(recvKeep<T> k, recvKeep<T> l)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    k = k.ΔClone();
    l = l.ΔClone();

    var kʗ1 = k;
    defer(kʗ1.v.ΔCopy().show, (@string)"recvDeferFieldWhole", ref ᒐ);
    k.AssignFrom(l);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferCall<T>(T xʗp, Action<ж<T>> f)
    where T : recvShower { GoFrame ᒐ = default; try
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    defer(Ꮡx.ValueSlot.ΔCopy().show, (@string)"recvDeferCall", ref ᒐ);
    f(Ꮡx);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferCallField<T>(recvKeep<T> kʗp, Action<ж<T>> f)
    where T : recvShower { GoFrame ᒐ = default; try
{
    ref var k = ref heap(kʗp.ΔClone(), out var Ꮡk);

    defer(Ꮡk.Value.v.ΔCopy().show, (@string)"recvDeferCallField", ref ᒐ);
    f(Ꮡk.Ꮡv);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
internal static partial void recvDeferLoop<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    foreach (var i in range(len(x))) {
        defer(x.ΔCopy().show, (@string)"recvDeferLoop", ref ᒐ);
        x[i] = 77;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferPtr<T>(ref T p)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    defer((p).ΔCopy().show, (@string)"recvDeferPtr", ref ᒐ);
    (p)[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferSlice<T>(slice<T> s)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    var sʗ1 = s;
    defer(sʗ1[0].ΔCopy().show, (@string)"recvDeferSlice", ref ᒐ);
    s[0][0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferLocal<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    var o = x.ΔCopy();
    var oʗ1 = o;
    defer(oʗ1.ΔCopy().show, (@string)"recvDeferLocal", ref ᒐ);
    o[0] = 77;
    x[1] = 78;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
internal static partial @string recvDeferBuild<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new()
{
    x = x.ΔCopy();

    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("recvDeferBuild[...].func1")] () => { GoFrame ᒐ = default; try {
        defer(x.ΔCopy().join, Ꮡb, ref ᒐ);
        x[0] = 77;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    return b.String();
}
internal static partial @string recvGoElem<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new()
{
    x = x.ΔCopy();

    var (c, w) = (new channel<@string>(0), new channel<bool>(0));
    goǃ(x.ΔCopy().send, c.AsSendOnly(), w);
    x[0] = 77;
    close(w);
    return ᐸꟷ(c);
}
internal static partial @string recvGoWhole<T>(T x, T y)
    where T : recvCoreShower<T>, IArray<nint>, new()
{
    x = x.ΔCopy();
    y = y.ΔCopy();

    var (c, w) = (new channel<@string>(0), new channel<bool>(0));
    goǃ(x.ΔCopy().send, c.AsSendOnly(), w);
    assign(ref x, y);
    close(w);
    return ᐸꟷ(c);
}
internal static partial @string recvGoCall<T>(T xʗp, Action<ж<T>> f)
    where T : recvShower
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var (c, w) = (new channel<@string>(0), new channel<bool>(0));
    goǃ(Ꮡx.ValueSlot.ΔCopy().send, c.AsSendOnly(), w);
    f(Ꮡx);
    close(w);
    return ᐸꟷ(c);
}

internal static partial void recvDeferVal<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer(ᴛ0 => ᴛ0.val(), x.ΔCopy(), ref ᒐ);
    x[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferMany<T>(T x, slice<@string> xs)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.many(ᴛ1, ᴛ2), x.ΔCopy(), (@string)"a", (@string)"b", ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.many(ᴛ1.ꓸꓸꓸ), x.ΔCopy(), xs, ref ᒐ);
    defer(ᴛ0 => ᴛ0.many(), x.ΔCopy(), ref ᒐ);
    x[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferValField<T>(recvKeep<T> k)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    k = k.ΔClone();

    var kʗ1 = k;
    defer(ᴛ0 => ᴛ0.val(), kʗ1.v.ΔCopy(), ref ᒐ);
    k.v[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvDeferValCall<T>(T xʗp, Action<ж<T>> f)
    where T : recvShower { GoFrame ᒐ = default; try
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    defer(ᴛ0 => ᴛ0.val(), Ꮡx.ValueSlot.ΔCopy(), ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.many(ᴛ1), Ꮡx.ValueSlot.ΔCopy(), (@string)"c", ref ᒐ);
    f(Ꮡx);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvGoVal<T>(T x, channel<bool> w)
    where T : recvCoreShower<T>, IArray<nint>, new()
{
    x = x.ΔCopy();

    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("recvGoVal[...].func1")] (T v) => {
        v.many("in");
        close(doneʗ1);
    }, x.ΔCopy());
    ᐸꟷ(done);
    x[0] = 77;
}

internal static partial void recvValue<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new()
{
    x = x.ΔCopy();

    var f = x.ΔCopy().show;
    x[0] = 77;
    f("recvValue");
}

internal static partial void recvValueCall<T>(T xʗp, Action<ж<T>> f)
    where T : recvShower
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var g = Ꮡx.ValueSlot.ΔCopy().show;
    f(Ꮡx);
    g("recvValueCall");
}

internal static partial void recvValueDefer<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    var f = x.ΔCopy().show;
    var fʗ1 = f;
    defer(fʗ1, (@string)"recvValueDefer", ref ᒐ);
    x[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvIface<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    recvShower s = x.ΔCopy();
    var sʗ1 = s;
    defer(sʗ1.show, (@string)"recvIface", ref ᒐ);
    x[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recvLiteral<T>(T x)
    where T : recvCoreShower<T>, IArray<nint>, new() { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("recvLiteral[...].func1")] (T v) => {
        v.show("recvLiteral");
    }, x.ΔCopy(), ref ᒐ);
    x[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredReceivers() {
    var (d, e) = (new recvDuo(new nint[]{1, 2}.array()), new recvDuo(new nint[]{8, 9}.array()));
    var r = new recvRec(array<nint>([1, 2]), "a");
    recvDeferVal(d);
    recvDeferMany(d, slice<@string>(["x"]));
    recvDeferValField(new recvKeep<recvDuo>(d.Clone(), 1));
    recvDeferValCall(d, [GoFunc("deferredReceivers.func1")] (ж<recvDuo> pΔ1) => {
        pΔ1.Value[0] = 77;
    });
    recvDeferValCall(r, [GoFunc("deferredReceivers.func2")] (ж<recvRec> pΔ2) => {
        pΔ2.a[0] = 77;
    });
    recvGoVal(d, default);
    fmt.Println(strings.Join(recvLog, "\n"));
    var (k, l) = (new recvKeep<recvDuo>(d.Clone(), 1), new recvKeep<recvDuo>(e.Clone(), 2));
    var poke = [GoFunc("deferredReceivers.func3")] (ж<recvDuo> pΔ3) => {
        pΔ3.Value[0] = 77;
    };
    var pokeRec = [GoFunc("deferredReceivers.func4")] (ж<recvRec> pΔ4) => {
        pΔ4.a[0] = 77;
    };
    recvDeferElem(d);
    recvDeferInc(d);
    recvDeferWhole(d, e);
    recvDeferField(k);
    recvDeferFieldWhole(k, l);
    recvDeferCall(d, poke);
    recvDeferCall(r, pokeRec);
    recvDeferCallField(k, poke);
    recvDeferCallField(new recvKeep<recvRec>(r.ΔClone(), 1), pokeRec);
    recvDeferLoop(d);
    var (p, s) = (d.Clone(), GoReflect.WithElemDims(new recvDuo[]{d.Clone()}.slice(), 2));
    recvDeferPtr(ref p);
    recvDeferSlice(s);
    recvDeferLocal(d);
    fmt.Println(recvDeferBuild(d), recvGoElem(d), recvGoWhole(d, e), recvGoCall(d, poke), recvGoCall(r, pokeRec));
    recvValue(d);
    recvValueCall(d, poke);
    recvValueCall(r, pokeRec);
    recvValueDefer(d);
    recvIface(d);
    recvLiteral(d);
    fmt.Println(d, e, r, k, l, p, s);
}

} // end main_package
