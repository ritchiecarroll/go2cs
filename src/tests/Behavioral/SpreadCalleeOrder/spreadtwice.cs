namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint wtotal;

internal static nint wh(nint n) {
    lnote(fmt.Sprint("h", n));
    wtotal += n;
    return n;
}

internal static (nint, nint) wg(nint n) {
    lnote(fmt.Sprint("g", n));
    return (n, n + 1);
}

internal static nint wf(nint a, nint b) {
    lnote(fmt.Sprint("f", a));
    return a + b;
}

internal static nint wk(nint a, nint b) {
    lnote(fmt.Sprint("k", a));
    return a + b;
}

internal static bool wok(nint n) {
    lnote(fmt.Sprint("ok", n));
    return n % 2 == 1;
}

partial struct wpair {
    internal nint a, b;
}

internal static (nint, nint) two(this wpair p) {
    lnote("two");
    return (p.a, p.b);
}

internal static wpair wmk(nint n) {
    lnote(fmt.Sprint("mk", n));
    return new wpair(n, 1);
}

internal static nint wpkgA;
internal static void initᴛwpkgA() {
    var evalᴛ1 = wh(1);
    var (ᴛ1, ᴛ2) = wg(2);
    wpkgA = wk(evalᴛ1, wf(ᴛ1, ᴛ2));
}
internal static nint wpkgB;
internal static void initᴛwpkgB() {
    var (ᴛ3, ᴛ4) = wg(3);
    wpkgB = wf(ᴛ3, ᴛ4);
}

internal static (bool, nint) wreturns() {
    var evalᴛ1 = wh(1);
    var (ᴛ5, ᴛ6) = wg(0);
    var evalᴛ2 = evalᴛ1 == wf(ᴛ5, ᴛ6) && wok(3);

    var (ᴛ7, ᴛ8) = wg(4);
    return (evalᴛ2, wf(ᴛ7, ᴛ8));
}

internal static void printTwoSpreads() { GoFrame ᒐ = default; try {
    fmt.Println(wpkgA, wpkgB);
    ltrace = default;

    var evalᴛ1 = wh(1);
    var (ᴛ9, ᴛ10) = wg(2);
    var evalᴛ2 = wk(evalᴛ1, wf(ᴛ9, ᴛ10));
    var (ᴛ11, ᴛ12) = wg(3);
    fmt.Println(evalᴛ2, wf(ᴛ11, ᴛ12));
    lflush("argument, later spread");
    var evalᴛ3 = wh(1);
    var (ᴛ13, ᴛ14) = wg(2);
    var evalᴛ4 = len(append(slice<nint>([evalᴛ3]), wf(ᴛ13, ᴛ14)));
    var (ᴛ15, ᴛ16) = wg(3);
    fmt.Println(evalᴛ4, wf(ᴛ15, ᴛ16));
    lflush("append, later spread");
    var evalᴛ5 = wh(1);
    var (ᴛ17, ᴛ18) = wg(2);
    var evalᴛ6 = min(evalᴛ5, wf(ᴛ17, ᴛ18));
    var evalᴛ7 = wh(1);
    var (ᴛ19, ᴛ20) = wg(1);
    var evalᴛ8 = slice<nint>([1, 2, 3, 4, 5]).slice(evalᴛ7, wf(ᴛ19, ᴛ20));
    var evalᴛ9 = wh(4);
    var (ᴛ21, ᴛ22) = wg(1);
    var evalᴛ10 = ((any)(evalᴛ9 + wf(ᴛ21, ᴛ22)))._<nint>();
    var (ᴛ23, ᴛ24) = wg(3);
    fmt.Println(evalᴛ6, evalᴛ8, evalᴛ10, wf(ᴛ23, ᴛ24));
    lflush("min, slice, assertion");
    var evalᴛ11 = wh(1);
    var (ᴛ25, ᴛ26) = wg(0);
    var evalᴛ12 = evalᴛ11 == wf(ᴛ25, ᴛ26) && wok(3);
    var (ᴛ27, ᴛ28) = wg(4);
    var a = evalᴛ12;
    nint b = wf(ᴛ27, ᴛ28);
    lflush("and, later spread");
    var evalᴛ13 = wh(2);
    var (ᴛ29, ᴛ30) = wg(0);
    var evalᴛ14 = evalᴛ13 == wf(ᴛ29, ᴛ30) || wok(4) || wok(5);
    var (ᴛ31, ᴛ32) = wg(4);
    var c = evalᴛ14;
    nint d = wf(ᴛ31, ᴛ32);
    lflush("or, later spread");
    var (ᴛ33, ᴛ34) = wreturns();
    fmt.Println(ᴛ33, ᴛ34);
    lflush("return");
    var evalᴛ15 = wh(1);
    var (ᴛ35, ᴛ36) = wmk(wh(2)).two();

    var (ᴛ37, ᴛ38) = wg(wk(evalᴛ15, wf(ᴛ35, ᴛ36)));
    nint e = wf(ᴛ37, ᴛ38);
    lflush("spread in a spread");
    fmt.Println(a, b, c, d, e);

    var evalᴛ16 = wh(1);
    var (ᴛ39, ᴛ40) = wg(2);
    nint v = new map<nint, nint>{[evalᴛ16] = 1, [2] = wf(ᴛ39, ᴛ40)}[2];
    nint w = wh(5);
    lflush("map literal of two");
    var evalᴛ17 = wh(1);
    var evalᴛ18 = wh(2);
    var evalᴛ19 = wh(3);
    var (ᴛ41, ᴛ42) = wg(evalᴛ19);
    var evalᴛ20 = new map<nint, nint>{[evalᴛ17] = evalᴛ18, [2] = wf(ᴛ41, ᴛ42)};
    var evalᴛ21 = wh(4);
    var (ᴛ43, ᴛ44) = wg(evalᴛ21);
    var evalᴛ22 = wf(ᴛ43, ᴛ44);
    nint x = evalᴛ20[2] + wtotal;
    nint y = evalᴛ22;
    lflush("map literal and a read");
    var evalᴛ23 = wh(1);
    var evalᴛ24 = wh(2);
    var (ᴛ45, ᴛ46) = wg(0);
    var evalᴛ25 = evalᴛ24 == wf(ᴛ45, ᴛ46) && wok(3);
    nint z = wtotal + evalᴛ23;
    var ok = evalᴛ25;
    lflush("read, then and");
    var evalᴛ26 = wh(2);
    var evalᴛ27 = wk(wtotal, evalᴛ26);
    var (ᴛ47, ᴛ48) = wg(wh(3));
    var evalᴛ28 = wf(ᴛ47, ᴛ48);
    var evalᴛ29 = wh(4);
    var (ᴛ49, ᴛ50) = wg(5);
    var evalᴛ30 = wk(evalᴛ29, wf(ᴛ49, ᴛ50));
    var (ᴛ51, ᴛ52) = wg(6);
    var s = slice<nint>([evalᴛ27, evalᴛ28, evalᴛ30, wf(ᴛ51, ᴛ52)]);
    lflush("read before every spread");
    fmt.Println(v, w, x, y, z, ok, s);

    defer([GoFunc("printTwoSpreads.func1")] () => {
        lflush("two spreads deferred");
    }, ref ᒐ);
    var evalᴛ31 = wh(1);
    var (ᴛ53, ᴛ54) = wg(2);
    var evalᴛ32 = wk(evalᴛ31, wf(ᴛ53, ᴛ54));
    var (ᴛ55, ᴛ56) = wg(3);
    defer(wk, evalᴛ32, wf(ᴛ55, ᴛ56), ref ᒐ);
    lflush("two spreads at defer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
