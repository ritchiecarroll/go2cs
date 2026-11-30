namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static slice<@string> ltrace;

internal static void lnote(@string s) { ltrace = append(ltrace, s); }

internal static void lflush(@string label) {
    fmt.Printf("%s: %s\n"u8, label, strings.Join(ltrace, ","));
    ltrace = default;
}

internal static slice<nint> lslice = [1];
internal static channel<nint> lch = new channel<nint>(1);

internal static (nint, nint) lg() {
    lnote("g");
    lslice = append(lslice, (nint)9);
    return (1, 2);
}

internal static (nint, nint) lgr() {
    var lchᴛ1 = lch.ᐸꟷ(5, ꓸꓸꓸ);
    switch (builtin.trySelect(lchᴛ1)) {
    case 0: {
        lnote("sent");
        break;
    }
    default: {
        lnote("full");
        break;
    }}
    return (1, 2);
}

internal static nint lf(nint a, nint b) {
    lnote("f");
    return a + b;
}

internal static nint lh() {
    lnote("h");
    return 3;
}

internal static nint lk(nint a, nint b) {
    lnote("k");
    return a + b;
}

internal static Func<nint, nint, nint> lpick() {
    lnote("pick");
    return lf;
}

internal static (nint, nint) ltwo() {
    lnote("two");
    return (4, 5);
}

partial struct lacc {
    internal nint n;
}

internal static lacc lmk(nint n) {
    lnote("mk");
    return new lacc(n);
}

internal static nint add(this lacc a, nint x, nint y) {
    lnote("add");
    return x + y + a.n;
}

partial struct lpt {
    public nint A, B;
}

internal static nint evalᴛ7ʗ = lh();
internal static (nint, nint) tupleᴛ5ʗ = lg();
internal static bool lpv = evalᴛ7ʗ == lf(tupleᴛ5ʗ.Item1, tupleᴛ5ʗ.Item2);
internal static nint evalᴛ8ʗ = lh();
internal static (nint, nint) tupleᴛ6ʗ = lg();
internal static nint lpv2 = lk(evalᴛ8ʗ, lf(tupleᴛ6ʗ.Item1, tupleᴛ6ʗ.Item2));
internal static nint lpr;
internal static void initᴛlpr() {
    var evalᴛ1 = lh();
    var (ᴛ1, ᴛ2) = lg();
    lpr = llater + evalᴛ1 + lf(ᴛ1, ᴛ2);
}
internal static nint llater = 1;

internal static nint lret() {
    var evalᴛ1 = lh();
    var (ᴛ3, ᴛ4) = lg();
    return evalᴛ1 + lf(ᴛ3, ᴛ4);
}

internal static (nint, nint) lretPair() {
    var evalᴛ1 = lh();

    var (ᴛ5, ᴛ6) = lg();
    return (evalᴛ1, lf(ᴛ5, ᴛ6));
}

internal static void printLeftCalls() {
    lflush("left package level");
    fmt.Println(lpv, lpv2, lpr);

    var evalᴛ1 = lh();
    var (ᴛ7, ᴛ8) = lg();
    var x = evalᴛ1 == lf(ᴛ7, ᴛ8);
    lflush("left define");
    var evalᴛ2 = lh();

    var (ᴛ9, ᴛ10) = lg();
    nint y = evalᴛ2 + lf(ᴛ9, ᴛ10);
    lflush("left var");
    nint z = 0;
    var evalᴛ3 = lh();
    var (ᴛ11, ᴛ12) = lg();
    z = evalᴛ3 + lf(ᴛ11, ᴛ12);
    lflush("left assign");
    var evalᴛ4 = lh();
    var (ᴛ13, ᴛ14) = lg();
    z += evalᴛ4 + lf(ᴛ13, ᴛ14);
    lflush("left op-assign");
    var evalᴛ5 = lh();
    var (ᴛ15, ᴛ16) = lg();
    lk(evalᴛ5, lf(ᴛ15, ᴛ16));
    lflush("left argument");
    var evalᴛ6 = lh();
    var (ᴛ17, ᴛ18) = lg();
    nint a = evalᴛ6;
    nint b = lf(ᴛ17, ᴛ18);
    lflush("left tuple");
    _ = lret();
    lflush("left return");
    (_, _) = lretPair();
    lflush("left return list");
    var evalᴛ7 = lh();
    var (ᴛ19, ᴛ20) = lg();
    if (evalᴛ7 == lf(ᴛ19, ᴛ20)) {
        lnote("then");
    }
    lflush("left if");
    for (nint i = 0; i < 1 && (lh() is var evalᴛ8 && lg() is var (ᴛ21, ᴛ22) && evalᴛ8 == lf(ᴛ21, ᴛ22) - i); i++) {
        lnote("body");
    }
    lflush("left for");
    switch (ᐧ) {
    case {} when (lh() is var evalᴛ9 && lg() is var (ᴛ23, ᴛ24) && evalᴛ9 == lf(ᴛ23, ᴛ24)): {
        lnote("case");
        break;
    }}

    lflush("left case");
    switch (6) {
    case var ᴛ when ᴛ == 1 || (lh() is var evalᴛ10 && lg() is var (ᴛ25, ᴛ26) && ᴛ == evalᴛ10 + lf(ᴛ25, ᴛ26)): {
        lnote("case");
        break;
    }}

    lflush("left tagged case");
    var evalᴛ11 = lh();
    var (ᴛ27, ᴛ28) = lg();
    var p = new lpt(A: evalᴛ11, B: lf(ᴛ27, ᴛ28));
    lflush("left literal");

    foreach (var (_, ok) in range(slice<bool>([false, true]))) {
        var w = ok && (lh() is var evalᴛ12 && lg() is var (ᴛ29, ᴛ30) && evalᴛ12 == lf(ᴛ29, ᴛ30));
        lflush(fmt.Sprintf("left and %v"u8, ok));
        w = !ok || (lh() is var evalᴛ13 && lg() is var (ᴛ31, ᴛ32) && evalᴛ13 == lf(ᴛ31, ᴛ32));
        lflush(fmt.Sprintf("left or %v"u8, ok));
        _ = w;
    }

    var evalᴛ14 = len(lslice);
    var (ᴛ33, ᴛ34) = lg();
    nint n = evalᴛ14 + lf(ᴛ33, ᴛ34);
    lflush(fmt.Sprintf("left len %d"u8, n));
    lch.ᐸꟷ(7);
    var evalᴛ15 = ᐸꟷ(lch);
    var (ᴛ35, ᴛ36) = lgr();
    nint r = evalᴛ15 + lf(ᴛ35, ᴛ36);
    lflush(fmt.Sprintf("left receive %d"u8, r));
    var (ᴛ37, ᴛ38) = lg();
    var evalᴛ16 = lf(ᴛ37, ᴛ38);
    var evalᴛ17 = lh();
    var (ᴛ39, ᴛ40) = ltwo();
    _ = evalᴛ16 + evalᴛ17 + lf(ᴛ39, ᴛ40);
    lflush("left two spreads");
    var evalᴛ18 = lh();
    var evalᴛ19 = lpick();
    var (ᴛ41, ᴛ42) = lg();
    _ = evalᴛ18 + evalᴛ19(ᴛ41, ᴛ42);
    lflush("left callee");
    var evalᴛ20 = lh();
    var evalᴛ21 = lmk(lh());
    var (ᴛ43, ᴛ44) = lg();
    _ = evalᴛ20 + evalᴛ21.add(ᴛ43, ᴛ44);
    lflush("left receiver");
    var (ᴛ45, ᴛ46) = lg();
    _ = lk(lf(ᴛ45, ᴛ46), lh());
    lflush("right of the spread");
    fmt.Println(x, y, z, a, b, p, n, r);

    func([GoFunc("printLeftCalls.func1")] () => {
        GoFrame ᒐ = default;
        try {
            defer([GoFunc("printLeftCalls.func1.1")] () => {
                lflush("left deferred");
            }, ref ᒐ);
            var evalᴛ22 = lh();
            var (ᴛ47, ᴛ48) = lg();
            defer(lk, evalᴛ22, lf(ᴛ47, ᴛ48), ref ᒐ);
            lflush("left defer statement");
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();

    while (len(lch) > 0) {
        ᐸꟷ(lch);
    }
}

} // end main_package
