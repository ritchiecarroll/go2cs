namespace go;

using fmt = fmt_package;
using lib = PromotedPointerEmbedDeferGo.lib_package;
using PromotedPointerEmbedDeferGo;

partial class main_package {

partial struct point {
    internal nint x, y;
}

internal static void Move(this ref point p, nint d) { p.x += d; }

internal static void Later(this ref point p, channel/*<-*/<nint> c) { c.ᐸꟷ(p.x * 10); }

internal static void Reset(this ref point p) { p.x = 0; }

internal static nint Get(this ref point p) { return p.x; }

internal static nint Show(this ref point p) {
    fmt.Println("show", p.x);
    return p.x;
}

internal static nint Ping(this ref point p, channel/*<-*/<nint> c) {
    c.ᐸꟷ(p.x);
    return p.x;
}

internal static void Report(this ref point p, nint n) { fmt.Println("void", n, p.x); }

partial struct outer {
    /*embed*/ internal ж<point> point;
}

partial struct deep {
    /*embed*/ internal outer outer;
}

partial struct mixed {
    internal @string name;
    /*embed*/ internal ж<point> point;
}

partial struct counted {
    /*embed*/ public ж<PromotedPointerEmbedDeferGo.lib_package.Counter> Counter;
}

partial struct midv {
    /*embed*/ internal point point;
}

partial struct ptrThenValue {
    /*embed*/ internal ж<midv> midv;
}

partial struct Counter {
    /*embed*/ public ж<PromotedPointerEmbedDeferGo.lib_package.Counter> ΔCounter;
}

partial struct wrap2 {
    /*embed*/ public ж<Counter> Counter;
}

partial struct alt /*outer*/;

// Go method set entry for 'alt.Get()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this alt recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Value.Get();

// Go method set entry for 'alt.Later()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Later(this alt recvᴛ, channel/*<-*/<nint> c) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Value.Later(c);

// Go method set entry for 'alt.Move()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Move(this alt recvᴛ, nint d) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Value.Move(d);

// Go method set entry for 'alt.Ping()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Ping(this alt recvᴛ, channel/*<-*/<nint> c) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Value.Ping(c);

// Go method set entry for 'alt.Report()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Report(this alt recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Value.Report(n);

// Go method set entry for 'alt.Reset()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Reset(this alt recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Value.Reset();

// Go method set entry for 'alt.Say()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Say(this alt recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Say();

// Go method set entry for 'alt.Show()', which outer promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Show(this alt recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<alt, outer>(ref recvᴛ).point.Value.Show();

partial struct chained {
    /*embed*/ public ж<PromotedPointerEmbedDeferGo.lib_package.Chain> Chain;
}

partial struct twoPtr {
    /*embed*/ internal ж<outer> outer;
}

partial struct twoPtrValue {
    /*embed*/ internal ж<ptrThenValue> ptrThenValue;
}

partial struct valueBelow {
    /*embed*/ internal ptrThenValue ptrThenValue;
}

partial struct pvpv {
    /*embed*/ internal ж<valueBelow> valueBelow;
}

partial struct panelHolder {
    /*embed*/ public ж<PromotedPointerEmbedDeferGo.lib_package.Panel> Panel;
}

partial struct panelValue {
    /*embed*/ public PromotedPointerEmbedDeferGo.lib_package.Panel Panel;
}

internal static nint moved(outer o) { GoFrame ᒐ = default; try {
    var oʗ1 = o;
    defer(oʗ1.point.Move, (nint)7, ref ᒐ);
    return o.x;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void reset(outer o) { GoFrame ᒐ = default; try {
    var oʗ1 = o;
    defer(oʗ1.point.Reset, ref ᒐ);
    o.Move(1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deepMoved(deep d) { GoFrame ᒐ = default; try {
    var dʗ1 = d;
    defer(dʗ1.outer.point.Move, (nint)3, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void ptrOuter(ж<outer> op) { GoFrame ᒐ = default; try {
    defer(op.Value.point.Move, (nint)2, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ got(outer o) { nint n = default; GoFrame ᒐ = default; try {
    var oʗ1 = o;
    defer([GoFunc("got.func1")] () => {
        var evalᴛ1 = oʗ1.Get();
        n += evalᴛ1;
    }, ref ᒐ);
    var oʗ2 = o;
    defer(oʗ2.point.Move, (nint)5, ref ᒐ);
    n = 0;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void rebound(outer o, ж<point> other) { GoFrame ᒐ = default; try {
    var oʗ1 = o;
    defer(oʗ1.point.Move, (nint)1000, ref ᒐ);
    o.point = other;
    o.Move(1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void foreign(counted c) { GoFrame ᒐ = default; try {
    var cʗ1 = c;
    defer(cʗ1.Counter.Add, (nint)9, ref ᒐ);
    c.Counter.Add(1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void valueAfterPointer(ptrThenValue v) { GoFrame ᒐ = default; try {
    var vʗ1 = v;
    defer(vʗ1.midv.of(midv.Ꮡpoint).Move, (nint)4, ref ᒐ);
    v.x = 50;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void renamed(Counter c) { GoFrame ᒐ = default; try {
    var cʗ1 = c;
    defer(cʗ1.ΔCounter.Add, (nint)10, ref ᒐ);
    c.ΔCounter = Ꮡ(new lib.Counter(N: 900));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void renamedDeep(wrap2 w) { GoFrame ᒐ = default; try {
    var wʗ1 = w;
    defer(wʗ1.Counter.Value.ΔCounter.Add, (nint)1, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void reboundAlt(ж<alt> Ꮡa) { GoFrame ᒐ = default; try {
    ref var a = ref Ꮡa.DerefOrNull();

    defer(Ꮡa.Value.point.Move, (nint)7, ref ᒐ);
    a.point = Ꮡ(new point(100, 0));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void chain(chained c) { GoFrame ᒐ = default; try {
    var cʗ1 = c;
    defer(cʗ1.Chain.Value.Tally.Plus, (nint)3, ref ᒐ);
    c.Chain.Swap();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void resultViaPointer(ж<outer> Ꮡop, ж<point> other) { GoFrame ᒐ = default; try {
    ref var op = ref Ꮡop.DerefOrNull();

    defer(ᴛ0 => ᴛ0.Show(), Ꮡop.Value.point, ref ᒐ);
    op.point = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void resultViaElement(slice<outer> os, ж<point> other) { GoFrame ᒐ = default; try {
    var osʗ1 = os;
    defer(ᴛ0 => ᴛ0.Show(), osʗ1[0].point, ref ᒐ);
    os[0].point = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void resultViaTwoPointers(twoPtr t, ж<point> other) { GoFrame ᒐ = default; try {
    var tʗ1 = t;
    defer(ᴛ0 => ᴛ0.Show(), tʗ1.outer.Value.point, ref ᒐ);
    t.outer.point = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawnedResult(ж<outer> Ꮡop, ж<point> other, channel<nint> c) {
    ref var op = ref Ꮡop.DerefOrNull();

    goǃ((ᴛ0, ᴛ1) => ᴛ0.Ping(ᴛ1), Ꮡop.Value.point, c.AsSendOnly());
    op.point = other;
}

internal static void valueEmbedViaPointer(ж<ptrThenValue> Ꮡop, ж<midv> other) { GoFrame ᒐ = default; try {
    ref var op = ref Ꮡop.DerefOrNull();

    defer(ᴛ0 => ᴛ0.Show(), Ꮡop.Value.midv.of(midv.Ꮡpoint), ref ᒐ);
    op.midv = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void valueEmbedViaElement(slice<ptrThenValue> vs, ж<midv> other) { GoFrame ᒐ = default; try {
    var vsʗ1 = vs;
    defer(ᴛ0 => ᴛ0.Show(), vsʗ1[0].midv.of(midv.Ꮡpoint), ref ᒐ);
    vs[0].midv = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void valueEmbedWrittenThrough(ptrThenValue v) { GoFrame ᒐ = default; try {
    var vʗ1 = v;
    defer(ᴛ0 => ᴛ0.Show(), vʗ1.midv.of(midv.Ꮡpoint), ref ᒐ);
    v.midv.point = new point(9, 0);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawnedValueEmbed(ж<ptrThenValue> Ꮡop, ж<midv> other, channel<nint> c) {
    ref var op = ref Ꮡop.DerefOrNull();

    goǃ((ᴛ0, ᴛ1) => ᴛ0.Ping(ᴛ1), Ꮡop.Value.midv.of(midv.Ꮡpoint), c.AsSendOnly());
    op.midv = other;
}

internal static void twoPointersThenValue(twoPtrValue t, ж<midv> other) { GoFrame ᒐ = default; try {
    var tʗ1 = t;
    defer(ᴛ0 => ᴛ0.Show(), tʗ1.ptrThenValue.Value.midv.of(midv.Ꮡpoint), ref ᒐ);
    t.ptrThenValue.midv = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pointerValuePointerValue(pvpv p, ж<midv> other) { GoFrame ᒐ = default; try {
    var pʗ1 = p;
    defer(ᴛ0 => ᴛ0.Show(), pʗ1.valueBelow.Value.ptrThenValue.midv.of(midv.Ꮡpoint), ref ᒐ);
    p.valueBelow.ptrThenValue.midv = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void twoPointersThenValueVoid(twoPtrValue t, ж<midv> other) { GoFrame ᒐ = default; try {
    var tʗ1 = t;
    defer(tʗ1.ptrThenValue.Value.midv.of(midv.Ꮡpoint).Report, (nint)77, ref ᒐ);
    t.ptrThenValue.midv = other;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueViaPointer(ж<outer> Ꮡop, ж<point> other) {
    ref var op = ref Ꮡop.DerefOrNull();

    var recvʗ1 = op.point;
    var f = [GoWrapper("(*point).Get-fm")] () => recvʗ1.Get();
    op.point = other;
    fmt.Println("value", f());
}

internal static partial void methodValueBelowPointer(ж<ptrThenValue> Ꮡvp, ж<midv> other) {
    ref var vp = ref Ꮡvp.DerefOrNull();

    var recvʗ1 = vp.midv.of(midv.Ꮡpoint);
    var f = [GoWrapper("(*point).Get-fm")] () => recvʗ1.Get();
    vp.midv = other;
    fmt.Println("value", f());
}

internal static partial void methodValueReassignedParameter(ж<point> Ꮡp, ж<point> other) {
    ref var p = ref Ꮡp.DerefOrNull();

    var recvʗ1 = Ꮡp;
    var f = [GoWrapper("(*point).Get-fm")] () => recvʗ1.Get();
    Ꮡp = other; p = ref Ꮡp.DerefOrNull();
    fmt.Println("value", f(), p.x);
}

internal static void reassignedParameter(ж<point> Ꮡp, ж<point> other) { GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    defer(ᴛ0 => ᴛ0.Show(), Ꮡp, ref ᒐ);
    Ꮡp = other; p = ref Ꮡp.DerefOrNull();
    _ = Ꮡp;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void reassignedPromotedParameter(ж<outer> Ꮡop, ж<outer> other) { GoFrame ᒐ = default; try {
    ref var op = ref Ꮡop.DerefOrNull();

    defer(ᴛ0 => ᴛ0.Show(), Ꮡop.Value.point, ref ᒐ);
    Ꮡop = other; op = ref Ꮡop.DerefOrNull();
    _ = Ꮡop;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void reassignedValueTailParameter(ж<midv> Ꮡp, ж<midv> other) { GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    defer(ᴛ0 => ᴛ0.Show(), Ꮡp.of(midv.Ꮡpoint), ref ᒐ);
    Ꮡp = other; p = ref Ꮡp.DerefOrNull();
    _ = Ꮡp;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueOfValue(outer o, ж<point> other) {
    var recvʗ1 = o.point;
    var f = recvʗ1.Get;
    o.point = other;
    fmt.Println("value", f());
}

internal static partial void methodValueOfValueBelowPointer(ptrThenValue t, ж<midv> other) {
    var recvʗ1 = t.midv.of(midv.Ꮡpoint);
    var f = recvʗ1.Get;
    t.midv = other;
    fmt.Println("value", f());
}

internal static void foreignTwoPointers(panelHolder ph) { GoFrame ᒐ = default; try {
    var phʗ1 = ph;
    defer(phʗ1.Panel.Value.Frame.nilcheck().Say, ref ᒐ);
    ph.Panel.Reframe(2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void foreignOnePointer(panelValue pv) { GoFrame ᒐ = default; try {
    var pvʗ1 = pv;
    defer(pvʗ1.Panel.Frame.nilcheck().Say, ref ᒐ);
    pv.Panel.Reframe(2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void foreignMethodValue(panelHolder ph) {
    var recvʗ1 = ph.Panel.Value.Frame.nilcheck();
    var f = recvʗ1.Say;
    ph.Panel.Reframe(2);
    f();
}

internal static partial void rangeReassignedParameter(ж<point> Ꮡp, slice<ж<point>> ps) { GoFrame ᒐ = default; try {
    ref var pΔ1 = ref Ꮡp.DerefOrNull();

    defer(ᴛ0 => ᴛ0.Show(), Ꮡp, ref ᒐ);
    var recvʗ1 = Ꮡp;
    var f = [GoWrapper("(*point).Get-fm")] () => recvʗ1.Get();
    foreach (var (_, vᴛ1) in range(ps)) {
        Ꮡp = vᴛ1;
        pΔ1 = ref Ꮡp.DerefOrNull();

    }
    fmt.Println("range", f(), pΔ1.x);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial interface shower {
    nint Show();
}

internal static partial void rangeReassignedInterface(shower sΔ1, slice<shower> ss) { GoFrame ᒐ = default; try {
    deferᶠ(sΔ1.Show, ref ᒐ);
    foreach (var (_, vᴛ1) in range(ss)) {
        sΔ1 = vᴛ1;

    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint Say(this ж<point> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        fmt.Println("say nil");
        return 0;
    }
    fmt.Println("say", p.x);
    return p.x;
}

internal static partial ж<point> /*r*/ namedResultReturned(ж<point> b) { ж<point> r = default; GoFrame ᒐ = default; try {
    defer(ᴛ0 => ᴛ0.Say(), r, ref ᒐ);
    var recvʗ1 = r;
    var f = [GoWrapper("(*point).Say-fm")] () => recvʗ1.Say();
    defer(ᴛ0 => ᴛ0(), f, ref ᒐ);
    r = b;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

partial interface sayer {
    nint Say();
}

internal static partial sayer /*s*/ namedInterfaceResult(ж<point> b) { sayer s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("namedInterfaceResult.func1")] () => {
        fmt.Println("recovered", recover() != nil);
    }, ref ᒐ);
    deferᶠ(s.Say, ref ᒐ);
    s = new pointжsayer(b);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static void nilEmbedded() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilEmbedded.func1")] () => {
        fmt.Println("recovered", recover() != nil);
    }, ref ᒐ);
    ref var o = ref heap<outer>(new outer(), out var Ꮡo);
    var oʗ1 = o;
    defer(ᴛ0 => ᴛ0.Show(), oʗ1.point, ref ᒐ);
    fmt.Println("past the defer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nilOuter() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilOuter.func1")] () => {
        fmt.Println("recovered", recover() != nil);
    }, ref ᒐ);
    ж<outer> op = default;
    var opʗ1 = op;
    defer(ᴛ0 => ᴛ0.Show(), opʗ1.Value.point, ref ᒐ);
    fmt.Println("past the defer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    ref var o = ref heap<outer>(new outer(Ꮡ(new point(5, 0))), out var Ꮡo);
    moved(o);
    var c = new channel<nint>(0);
    var oʗ1 = o;
    goǃ(oʗ1.point.Later, c.AsSendOnly());
    var evalᴛ1 = ᐸꟷ(c);
    fmt.Println(o.x, evalᴛ1);
    reset(o);
    fmt.Println(o.x);
    ref var d = ref heap<deep>(new deep(new outer(Ꮡ(new point(1, 0)))), out var Ꮡd);
    deepMoved(d);
    var dʗ1 = d;
    goǃ(dʗ1.outer.point.Later, c.AsSendOnly());
    var evalᴛ2 = ᐸꟷ(c);
    fmt.Println(d.x, evalᴛ2);
    ptrOuter(Ꮡo);
    var evalᴛ3 = got(o);
    fmt.Println(o.x, evalᴛ3);
    ref var m = ref heap<mixed>(new mixed("m", Ꮡ(new point(4, 0))), out var Ꮡm);
    var mʗ1 = m;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        var mʗ2 = mʗ1;
        defer(mʗ2.point.Move, (nint)6, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var mʗ3 = m;
    goǃ(mʗ3.point.Later, c.AsSendOnly());
    var evalᴛ4 = ᐸꟷ(c);
    fmt.Println(m.name, m.x, evalᴛ4);
    var other = Ꮡ(new point());
    rebound(o, other);
    fmt.Println(o.x, other.x);
    ref var k = ref heap<counted>(new counted(Ꮡ(new lib.Counter(N: 2))), out var Ꮡk);
    foreign(k);
    var kʗ1 = k;
    goǃ(kʗ1.Counter.Report, c.AsSendOnly());
    var evalᴛ5 = ᐸꟷ(c);
    fmt.Println(k.N, evalᴛ5);
    var v = new ptrThenValue(Ꮡ(new midv(new point(1, 0))));
    valueAfterPointer(v);
    fmt.Println(v.x);
    var rc = new Counter(Ꮡ(new lib.Counter(N: 1)));
    var keepCounter = rc.ΔCounter;
    renamed(rc);
    fmt.Println(keepCounter.N, rc.N);
    var w = new wrap2(Ꮡ(new Counter(Ꮡ(new lib.Counter(N: 3)))));
    renamedDeep(w);
    fmt.Println(w.N);
    var start = Ꮡ(new point(5, 0));
    var a = Ꮡ(new alt(new outer(start)));
    reboundAlt(a);
    fmt.Println(start.x, (~a).x);
    var ch = new chained(lib.NewChain(1));
    var oldTally = ch.Tally;
    chain(ch);
    fmt.Println(oldTally.N, ch.N);
    resultViaPointer(Ꮡ(new outer(Ꮡ(new point(1, 0)))), Ꮡ(new point(2, 0)));
    resultViaElement([new(Ꮡ(new point(1, 0)))], Ꮡ(new point(2, 0)));
    resultViaTwoPointers(new twoPtr(Ꮡ(new outer(Ꮡ(new point(1, 0))))), Ꮡ(new point(2, 0)));
    spawnedResult(Ꮡ(new outer(Ꮡ(new point(1, 0)))), Ꮡ(new point(2, 0)), c);
    fmt.Println("ping", ᐸꟷ(c));
    nilEmbedded();
    nilOuter();
    valueEmbedViaPointer(Ꮡ(new ptrThenValue(Ꮡ(new midv(new point(1, 0))))), Ꮡ(new midv(new point(2, 0))));
    valueEmbedViaElement([new(Ꮡ(new midv(new point(1, 0))))], Ꮡ(new midv(new point(2, 0))));
    valueEmbedWrittenThrough(new ptrThenValue(Ꮡ(new midv(new point(1, 0)))));
    spawnedValueEmbed(Ꮡ(new ptrThenValue(Ꮡ(new midv(new point(1, 0))))), Ꮡ(new midv(new point(2, 0))), c);
    fmt.Println("ping", ᐸꟷ(c));
    twoPointersThenValue(new twoPtrValue(Ꮡ(new ptrThenValue(Ꮡ(new midv(new point(1, 0)))))), Ꮡ(new midv(new point(2, 0))));
    pointerValuePointerValue(new pvpv(Ꮡ(new valueBelow(new ptrThenValue(Ꮡ(new midv(new point(1, 0))))))), Ꮡ(new midv(new point(2, 0))));
    twoPointersThenValueVoid(new twoPtrValue(Ꮡ(new ptrThenValue(Ꮡ(new midv(new point(1, 0)))))), Ꮡ(new midv(new point(2, 0))));
    methodValueViaPointer(Ꮡ(new outer(Ꮡ(new point(1, 0)))), Ꮡ(new point(2, 0)));
    methodValueBelowPointer(Ꮡ(new ptrThenValue(Ꮡ(new midv(new point(1, 0))))), Ꮡ(new midv(new point(2, 0))));
    methodValueReassignedParameter(Ꮡ(new point(1, 0)), Ꮡ(new point(2, 0)));
    reassignedParameter(Ꮡ(new point(1, 0)), Ꮡ(new point(2, 0)));
    reassignedPromotedParameter(Ꮡ(new outer(Ꮡ(new point(1, 0)))), Ꮡ(new outer(Ꮡ(new point(2, 0)))));
    reassignedValueTailParameter(Ꮡ(new midv(new point(1, 0))), Ꮡ(new midv(new point(2, 0))));
    methodValueOfValue(new outer(Ꮡ(new point(1, 0))), Ꮡ(new point(2, 0)));
    methodValueOfValueBelowPointer(new ptrThenValue(Ꮡ(new midv(new point(1, 0)))), Ꮡ(new midv(new point(2, 0))));
    foreignTwoPointers(new panelHolder(lib.NewPanel(1)));
    foreignOnePointer(new panelValue(lib.NewPanel(1).Value));
    foreignMethodValue(new panelHolder(lib.NewPanel(1)));
    rangeReassignedParameter(Ꮡ(new point(1, 0)), [Ꮡ(new point(2, 0))]);
    rangeReassignedInterface(new pointжshower(Ꮡ(new point(1, 0))), [new pointжshower(Ꮡ(new point(2, 0)))]);
    namedResultReturned(Ꮡ(new point(2, 0)));
    namedInterfaceResult(Ꮡ(new point(2, 0)));
}

} // end main_package
