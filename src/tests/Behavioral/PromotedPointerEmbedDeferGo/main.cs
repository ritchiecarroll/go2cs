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
    c.Counter.Value.Add(1);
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
}

} // end main_package
