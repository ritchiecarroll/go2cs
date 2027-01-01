namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct rbox {
    internal nint n;
}

partial struct router {
    /*embed*/ internal rbox rbox;
}

partial interface rshower {
    void show(nint n);
}

internal static void rnote(@string s, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.slice();

    lnote(fmt.Sprint(s, n));
}

internal static rbox rmk(nint n) {
    rnote("mk", n);
    return new rbox(n);
}

internal static ж<rbox> rpmk(nint n) {
    rnote("pmk", n);
    return Ꮡ(new rbox(n));
}

internal static router remk(nint n) {
    rnote("outer", n);
    return new router(new rbox(n));
}

internal static rshower rimk(nint n) {
    rnote("iface", n);
    return new rbox(n);
}

internal static (nint, nint) rpair(nint n) {
    rnote("pair", n);
    rlist[1].n++;
    return (n, n + 1);
}

internal static nint rcount(params ꓸꓸꓸnint xʗp) {
    var x = xʗp.slice();

    rnote("count"u8, x.ꓸꓸꓸ);
    return len(x);
}

internal static slice<byte> rbytes(nint n) {
    rnote("bytes", n);
    return [(byte)('a' + n)];
}

internal static void show(this rbox r, nint n) { rnote("show", r.n, n); }
internal static void two(this rbox r, nint a, nint b) { rnote("two", r.n, a, b); }

internal static void many(this rbox r, params ꓸꓸꓸnint xʗp) {
    var x = xʗp.sslice();

    rnote("many"u8, appendꓸꓸꓸ(slice<nint>([r.n]), x).ꓸꓸꓸ);
}

internal static rbox self(this rbox r, nint n) {
    rnote("self", r.n, n);
    return new rbox(n);
}

internal static void pshow(this ref rbox r, nint n) { rnote("pshow", r.n, n); }

internal static void send(this rbox r, channel/*<-*/<nint> c, nint n) {
    rnote("send", r.n, n);
    c.ᐸꟷ(n);
}

internal static slice<rbox> rlist;

internal static partial void rdefer(@string label, Action f) {
    rlist = [new(1), new(2), new(3)];
    f();
    lflush(label);
}

internal static void printDeferredReceivers() {
    rdefer("value", [GoFunc("printDeferredReceivers.func1")] () => { GoFrame ᒐ = default; try {
        var evalᴛ1 = rmk(1);
        var (ᴛ1, ᴛ2) = rpair(wh(2));
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ1, rcount(ᴛ1, ᴛ2), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("value, two", [GoFunc("printDeferredReceivers.func2")] () => { GoFrame ᒐ = default; try {
        var evalᴛ2 = rmk(1);
        var evalᴛ3 = wh(3);
        var (ᴛ3, ᴛ4) = rpair(wh(2));
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.two(ᴛ1, ᴛ2), evalᴛ2, evalᴛ3, rcount(ᴛ3, ᴛ4), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("literal", [GoFunc("printDeferredReceivers.func3")] () => { GoFrame ᒐ = default; try {
        var evalᴛ4 = wh(1);
        var (ᴛ5, ᴛ6) = rpair(wh(2));
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), new rbox(evalᴛ4), rcount(ᴛ5, ᴛ6), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("chain", [GoFunc("printDeferredReceivers.func4")] () => { GoFrame ᒐ = default; try {
        var evalᴛ5 = rmk(1).self(wh(3));
        var (ᴛ7, ᴛ8) = rpair(wh(2));
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ5, rcount(ᴛ7, ᴛ8), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("pointer read", [GoFunc("printDeferredReceivers.func5")] () => { GoFrame ᒐ = default; try {
        var evalᴛ6 = rpmk(1);
        var evalᴛ7 = wh(2);
        var (ᴛ9, ᴛ10) = rpair(evalᴛ7);
        var evalᴛ8 = rcount(ᴛ9, ᴛ10);
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), (~evalᴛ6), evalᴛ8, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("dereference", [GoFunc("printDeferredReceivers.func6")] () => { GoFrame ᒐ = default; try {
        var evalᴛ9 = rpmk(1);
        var evalᴛ10 = wh(2);
        var (ᴛ11, ᴛ12) = rpair(evalᴛ10);
        var evalᴛ11 = rcount(ᴛ11, ᴛ12);
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), (evalᴛ9.Value), evalᴛ11, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("promoted", [GoFunc("printDeferredReceivers.func7")] () => { GoFrame ᒐ = default; try {
        var evalᴛ12 = remk(1);
        var (ᴛ13, ᴛ14) = rpair(wh(2));
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ12, rcount(ᴛ13, ᴛ14), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("field", [GoFunc("printDeferredReceivers.func8")] () => { GoFrame ᒐ = default; try {
        var evalᴛ13 = remk(1);
        var (ᴛ15, ᴛ16) = rpair(wh(2));
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ13.rbox, rcount(ᴛ15, ᴛ16), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("element", [GoFunc("printDeferredReceivers.func9")] () => { GoFrame ᒐ = default; try {
        var evalᴛ14 = wh(1);
        var evalᴛ15 = wh(2);
        var (ᴛ17, ᴛ18) = rpair(evalᴛ15);
        var evalᴛ16 = rcount(ᴛ17, ᴛ18);
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), rlist[evalᴛ14], evalᴛ16, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("variadic", [GoFunc("printDeferredReceivers.func10")] () => { GoFrame ᒐ = default; try {
        var evalᴛ17 = rmk(1);
        var (ᴛ19, ᴛ20) = rpair(wh(2));
        var evalᴛ18 = rcount(ᴛ19, ᴛ20);
        var evalᴛ19 = wh(4);
        var (ᴛ21, ᴛ22) = rpair(wh(5));
        defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.many(ᴛ1, ᴛ2, ᴛ3), evalᴛ17, evalᴛ18, evalᴛ19, rcount(ᴛ21, ᴛ22), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("spread in the receiver", [GoFunc("printDeferredReceivers.func11")] () => { GoFrame ᒐ = default; try {
        var (ᴛ23, ᴛ24) = rpair(wh(1));
        var evalᴛ20 = rmk(rcount(ᴛ23, ᴛ24));
        var (ᴛ25, ᴛ26) = rpair(wh(2));
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ20, rcount(ᴛ25, ᴛ26), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("read beside", [GoFunc("printDeferredReceivers.func12")] () => { GoFrame ᒐ = default; try {
        var evalᴛ21 = rmk(1);
        var evalᴛ22 = wh(2);
        var (ᴛ27, ᴛ28) = rpair(evalᴛ22);
        var evalᴛ23 = rcount(ᴛ27, ᴛ28);
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ21, rlist[1].n + evalᴛ23, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("own spread", [GoFunc("printDeferredReceivers.func13")] () => { GoFrame ᒐ = default; try {
        var evalᴛ24 = wh(1);
        var evalᴛ25 = wh(2);
        var (ᴛ29, ᴛ30) = rpair(evalᴛ25);
        var evalᴛ26 = rcount(ᴛ29, ᴛ30);
        var evalᴛ27 = rpair(evalᴛ26);
        defer((ᴛ0, ᴛ1) => ᴛ0.two(ᴛ1.Item1, ᴛ1.Item2), rlist[evalᴛ24], evalᴛ27, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("own spread, call", [GoFunc("printDeferredReceivers.func14")] () => { GoFrame ᒐ = default; try {
        var evalᴛ28 = rmk(1);
        defer((ᴛ0, ᴛ1) => ᴛ0.two(ᴛ1.Item1, ᴛ1.Item2), evalᴛ28, rpair(wh(2)), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("pointer method", [GoFunc("printDeferredReceivers.func15")] () => { GoFrame ᒐ = default; try {
        var evalᴛ29 = rpmk(1);
        var (ᴛ31, ᴛ32) = rpair(wh(2));
        defer(evalᴛ29.pshow, rcount(ᴛ31, ᴛ32), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("printDeferredReceivers.func16")] () => { GoFrame ᒐ = default; try {
        var evalᴛ30 = rimk(1);
        var (ᴛ33, ᴛ34) = rpair(wh(2));
        defer(evalᴛ30.show, rcount(ᴛ33, ᴛ34), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("no call", [GoFunc("printDeferredReceivers.func17")] () => { GoFrame ᒐ = default; try {
        ref var b = ref heap<rbox>(new rbox(5), out var Ꮡb);
        var (ᴛ35, ᴛ36) = rpair(wh(2));
        var bʗ1 = b;
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), bʗ1, rcount(ᴛ35, ᴛ36), ref ᒐ);
        b.n = 6;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("loop", [GoFunc("printDeferredReceivers.func18")] () => { GoFrame ᒐ = default; try {
        foreach (var i in range(2)) {
            var evalᴛ31 = rmk(i);
            var (ᴛ37, ᴛ38) = rpair(wh(i + 5));
            defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ31, rcount(ᴛ37, ᴛ38), ref ᒐ);
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    rdefer("go", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("printDeferredReceivers.func19")] () => {
        var c = new channel<nint>(0);
        var evalᴛ32 = rmk(1);
        var (ᴛ39, ᴛ40) = rpair(wh(2));
        goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.send(ᴛ1, ᴛ2), evalᴛ32, c.AsSendOnly(), rcount(ᴛ39, ᴛ40));
        ᐸꟷ(c);
    });
    rdefer("go literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("printDeferredReceivers.func20")] () => {
        var c = new channel<nint>(0);
        var evalᴛ33 = wh(1);
        var evalᴛ34 = wh(3);
        var (ᴛ41, ᴛ42) = rpair(wh(2));
        goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.send(ᴛ1, ᴛ2), new rbox(evalᴛ33), c.AsSendOnly(), evalᴛ34 + rcount(ᴛ41, ᴛ42));
        ᐸꟷ(c);
    });
}

internal static partial void printStoresByBytes() {
    var m = new map<@string, nint>{};
    nint x = 0;
    var evalᴛ1 = rbytes(1);
    var evalᴛ2 = wh(2);
    var (ᴛ43, ᴛ44) = rpair(evalᴛ2);
    var evalᴛ3 = rcount(ᴛ43, ᴛ44);
    m[((@string)evalᴛ1)] = evalᴛ3;
    lflush("store");
    var evalᴛ4 = slice<byte>("q"u8);
    var evalᴛ5 = rbytes(1);
    var evalᴛ6 = evalᴛ5[..0];
    var evalᴛ7 = appendꓸꓸꓸ(evalᴛ4, evalᴛ6);
    var evalᴛ8 = wh(2);
    var (ᴛ45, ᴛ46) = rpair(evalᴛ8);
    var evalᴛ9 = rcount(ᴛ45, ᴛ46);

    var (ᴛ47, ᴛ48) = rpair(evalᴛ9);
    (x, m[((@string)evalᴛ7)]) = (ᴛ47, ᴛ48);
    lflush("two values");
    var evalᴛ10 = rbytes(3);
    var evalᴛ11 = wh(4);
    var evalᴛ12 = wh(2);
    var (ᴛ49, ᴛ50) = rpair(evalᴛ12);
    var evalᴛ13 = rcount(ᴛ49, ᴛ50);
    (m[((@string)evalᴛ10)], x) = (evalᴛ11, evalᴛ13);
    lflush("two stores");
    var evalᴛ14 = rbytes(4);
    var evalᴛ15 = rbytes(1);
    var evalᴛ16 = m[builtin.tmpstring(evalᴛ15)];
    var evalᴛ17 = wh(2);
    var (ᴛ51, ᴛ52) = rpair(evalᴛ17);
    var evalᴛ18 = rcount(ᴛ51, ᴛ52);
    m[((@string)evalᴛ14)] = evalᴛ16 + evalᴛ18;
    lflush("store and lookup");
    var b = slice<byte>("k"u8);
    var bʗ1 = b;
    [GoFunc("printStoresByBytes.func1")] nint write() {
        bʗ1[0] = (byte)'z';
        return 7;
    }
    var evalᴛ19 = write();
    m[((@string)b)] = evalᴛ19;
    fmt.Println(m, x);
}

} // end main_package
