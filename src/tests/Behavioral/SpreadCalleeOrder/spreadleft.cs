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

internal static (nint, nint) pair(this lacc a) {
    lnote("pair");
    return (a.n, 1);
}

partial struct lpt {
    public nint A, B;
}

internal static bool lpVal;
internal static bool lqVal;

internal static bool lp() {
    lnote("p");
    return lpVal;
}

internal static bool lq() {
    lnote("q");
    return lqVal;
}

internal static bool lfb(nint a, nint b) {
    lnote("fb");
    return a + b < 0;
}

internal static nint lcnt(slice<any> xs) {
    lnote(fmt.Sprint("cnt ", xs[0]));
    return len(xs);
}

internal static nint evalᴛ7ʗ = lh();
internal static (nint, nint) tupleᴛ5ʗ = lg();
internal static bool lpv = evalᴛ7ʗ == lf(tupleᴛ5ʗ.Item1, tupleᴛ5ʗ.Item2);
internal static nint evalᴛ8ʗ = lh();
internal static (nint, nint) tupleᴛ6ʗ = lg();
internal static nint lpv2 = lk(evalᴛ8ʗ, lf(tupleᴛ6ʗ.Item1, tupleᴛ6ʗ.Item2));

internal static (nint, nint) tupleᴛ7ʗ = lmk(2).pair();
internal static nint lpp = lf(tupleᴛ7ʗ.Item1, tupleᴛ7ʗ.Item2);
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

internal static slice<nint> lrs = [10, 20];

internal static (nint, nint) lgw() {
    lnote("g");
    lrs[0] = 5;
    return (1, 2);
}

internal static nint lidx() {
    lnote("idx");
    return 0;
}

internal static nint lst() {
    lnote("st");
    return 0;
}

internal static @string lstr(nint a, nint b) {
    lnote("str");
    return fmt.Sprint(a + b);
}

internal static any lwrap(nint a, nint b) {
    lnote("wrap");
    return a + b;
}

internal static bool lretAnd(bool p) {
    var evalᴛ1 = lh();
    var (ᴛ5, ᴛ6) = lg();
    return evalᴛ1 == lf(ᴛ5, ᴛ6) && p;
}

internal static nint lb2i(bool b) {
    if (b) {
        return 1;
    }
    return 0;
}

internal static (nint, nint) lretPair() {
    var evalᴛ1 = lh();

    var (ᴛ7, ᴛ8) = lg();
    return (evalᴛ1, lf(ᴛ7, ᴛ8));
}

internal static void printLeftCalls() {
    lflush("left package level");
    fmt.Println(lpv, lpv2, lpr, lpp);

    var evalᴛ1 = lh();
    var (ᴛ9, ᴛ10) = lg();
    var x = evalᴛ1 == lf(ᴛ9, ᴛ10);
    lflush("left define");
    var evalᴛ2 = lh();

    var (ᴛ11, ᴛ12) = lg();
    nint y = evalᴛ2 + lf(ᴛ11, ᴛ12);
    lflush("left var");
    nint z = 0;
    var evalᴛ3 = lh();
    var (ᴛ13, ᴛ14) = lg();
    z = evalᴛ3 + lf(ᴛ13, ᴛ14);
    lflush("left assign");
    var evalᴛ4 = lh();
    var (ᴛ15, ᴛ16) = lg();
    z += evalᴛ4 + lf(ᴛ15, ᴛ16);
    lflush("left op-assign");
    var evalᴛ5 = lh();
    var (ᴛ17, ᴛ18) = lg();
    lk(evalᴛ5, lf(ᴛ17, ᴛ18));
    lflush("left argument");
    var evalᴛ6 = lh();
    var (ᴛ19, ᴛ20) = lg();
    nint a = evalᴛ6;
    nint b = lf(ᴛ19, ᴛ20);
    lflush("left tuple");
    _ = lret();
    lflush("left return");
    (_, _) = lretPair();
    lflush("left return list");
    var evalᴛ7 = lh();
    var (ᴛ21, ᴛ22) = lg();
    if (evalᴛ7 == lf(ᴛ21, ᴛ22)) {
        lnote("then");
    }
    lflush("left if");
    for (nint i = 0; i < 1 && ((lh()) is var evalᴛ8 && lg() is var (ᴛ23, ᴛ24) && evalᴛ8 == lf(ᴛ23, ᴛ24) - i); i++) {
        lnote("body");
    }
    lflush("left for");
    switch (ᐧ) {
    case {} when ((lh()) is var evalᴛ9 && lg() is var (ᴛ25, ᴛ26) && evalᴛ9 == lf(ᴛ25, ᴛ26)): {
        lnote("case");
        break;
    }}

    lflush("left case");
    switch (6) {
    case var ᴛ when ᴛ == 1 || ((lh()) is var evalᴛ10 && lg() is var (ᴛ27, ᴛ28) && ᴛ == evalᴛ10 + lf(ᴛ27, ᴛ28)): {
        lnote("case");
        break;
    }}

    lflush("left tagged case");
    var evalᴛ11 = lh();
    var (ᴛ29, ᴛ30) = lg();
    var p = new lpt(A: evalᴛ11, B: lf(ᴛ29, ᴛ30));
    lflush("left literal");

    foreach (var (_, ok) in range(slice<bool>([false, true]))) {
        var w = ok && ((lh()) is var evalᴛ12 && lg() is var (ᴛ31, ᴛ32) && evalᴛ12 == lf(ᴛ31, ᴛ32));
        lflush(fmt.Sprintf("left and %v"u8, ok));
        w = !ok || ((lh()) is var evalᴛ13 && lg() is var (ᴛ33, ᴛ34) && evalᴛ13 == lf(ᴛ33, ᴛ34));
        lflush(fmt.Sprintf("left or %v"u8, ok));
        _ = w;
    }

    foreach (var (_, pv) in range(slice<bool>([false, true]))) {
        (lpVal, lqVal) = (pv, true);
        var ok = true;
        var u = ok && ((lp() && lq()) is var evalᴛ14 && lg() is var (ᴛ35, ᴛ36) && (evalᴛ14) == lfb(ᴛ35, ᴛ36));
        lflush(fmt.Sprintf("left grouped and %v %v"u8, pv, u));
        switch (ᐧ) {
        case {} when ((lp() || lq()) is var evalᴛ15 && lg() is var (ᴛ37, ᴛ38) && (evalᴛ15) == lfb(ᴛ37, ᴛ38)): {
            lnote("case");
            break;
        }}

        lflush(fmt.Sprintf("left grouped case %v"u8, pv));
        nint ba = 1;
        nint bb = 2;
        if (pv) {
            bb = 1;
        }
        var c = ok && ((ba == bb) is var evalᴛ16 && lg() is var (ᴛ39, ᴛ40) && lcnt(slice<any>([evalᴛ16, lf(ᴛ39, ᴛ40)])) > 0);
        lflush(fmt.Sprintf("left equality element %v %v"u8, pv, c));
        var (bx, by) = (pv, false);
        var d = ok && ((bx == by) is var evalᴛ17 && lg() is var (ᴛ41, ᴛ42) && lcnt(slice<any>([evalᴛ17, lf(ᴛ41, ᴛ42)])) > 0);
        lflush(fmt.Sprintf("left bool equality element %v %v"u8, pv, d));
    }

    _ = lretAnd(true);
    lflush("left in a left operand");
    foreach (var (_, qv) in range(slice<bool>([false, true]))) {
        var pv = true;
        var e = pv && ((lh()) is var evalᴛ18 && lg() is var (ᴛ43, ᴛ44) && (evalᴛ18 == lf(ᴛ43, ᴛ44) || qv));
        lflush(fmt.Sprintf("left in a nested left operand %v %v"u8, qv, e));
    }
    lpVal = true;
    var evalᴛ19 = lk(1, 2);
    var (ᴛ45, ᴛ46) = lg();
    nint kk = evalᴛ19 + lb2i(lfb(ᴛ45, ᴛ46) && lp());
    lflush(fmt.Sprintf("left of the and %d"u8, kk));
    var evalᴛ20 = lh();
    var (ᴛ47, ᴛ48) = lg();
    var lm = new map<nint, nint>{[evalᴛ20] = lf(ᴛ47, ᴛ48)};
    lflush(fmt.Sprintf("left in a map literal %d"u8, len(lm)));

    var evalᴛ21 = len(lslice);
    var (ᴛ49, ᴛ50) = lg();
    nint n = evalᴛ21 + lf(ᴛ49, ᴛ50);
    lflush(fmt.Sprintf("left len %d"u8, n));
    lch.ᐸꟷ(7);
    var evalᴛ22 = ᐸꟷ(lch);
    var (ᴛ51, ᴛ52) = lgr();
    nint r = evalᴛ22 + lf(ᴛ51, ᴛ52);
    lflush(fmt.Sprintf("left receive %d"u8, r));
    var (ᴛ53, ᴛ54) = lg();
    var evalᴛ23 = lf(ᴛ53, ᴛ54);
    var evalᴛ24 = lh();
    var (ᴛ55, ᴛ56) = ltwo();
    _ = evalᴛ23 + evalᴛ24 + lf(ᴛ55, ᴛ56);
    lflush("left two spreads");
    var evalᴛ25 = lh();
    var evalᴛ26 = lpick();
    var (ᴛ57, ᴛ58) = lg();
    _ = evalᴛ25 + evalᴛ26(ᴛ57, ᴛ58);
    lflush("left callee");
    var evalᴛ27 = lh();
    var evalᴛ28 = lmk(lh());
    var (ᴛ59, ᴛ60) = lg();
    _ = evalᴛ27 + evalᴛ28.add(ᴛ59, ᴛ60);
    lflush("left receiver");
    var (ᴛ61, ᴛ62) = lg();
    _ = lk(lf(ᴛ61, ᴛ62), lh());
    lflush("right of the spread");
    var evalᴛ29 = lh();
    var (ᴛ63, ᴛ64) = lmk(5).pair();
    _ = evalᴛ29 + lf(ᴛ63, ᴛ64);
    lflush("inside the spread");
    var evalᴛ30 = lidx();
    var (ᴛ65, ᴛ66) = lgw();
    var evalᴛ31 = lf(ᴛ65, ᴛ66);
    nint rx = lrs[evalᴛ30] + evalᴛ31;
    lflush(fmt.Sprintf("read beside a spread %d"u8, rx));
    lrs[0] = 10;
    var evalᴛ32 = lidx();
    var evalᴛ33 = lk(lrs[evalᴛ32], 0);
    var (ᴛ67, ᴛ68) = lgw();
    var evalᴛ34 = lf(ᴛ67, ᴛ68);
    nint ry = evalᴛ33 + lrs[0] + evalᴛ34;
    lflush(fmt.Sprintf("read beside a spread, later read %d"u8, ry));
    var lcm = new map<nint, nint>{[3] = 7};
    var evalᴛ35 = lidx();
    var (ᴛ69, ᴛ70) = lg();
    var (cv, cok) = lcm[evalᴛ35 + lf(ᴛ69, ᴛ70), ꟷ];
    lflush(fmt.Sprintf("comma-ok map read %d %v"u8, cv, cok));
    var evalᴛ36 = lidx();
    var (ᴛ71, ᴛ72) = lg();
    (cv, cok) = lcm[evalᴛ36 + lf(ᴛ71, ᴛ72), ꟷ];
    lflush(fmt.Sprintf("comma-ok map assignment %d %v"u8, cv, cok));
    var lchs = slice<channel<nint>>([default, default, default, new channel<nint>(1)]);
    lchs[3].ᐸꟷ(9);
    var evalᴛ37 = lidx();
    var (ᴛ73, ᴛ74) = lg();
    var (cr, crok) = ᐸꟷ(lchs[evalᴛ37 + lf(ᴛ73, ᴛ74)], ꟷ);
    lflush(fmt.Sprintf("comma-ok receive %d %v"u8, cr, crok));
    var lifs = slice<any>([(nint)0, (nint)0, (nint)0, (nint)5]);
    var evalᴛ38 = lidx();
    var (ᴛ75, ᴛ76) = lg();
    var (cn, cnok) = lifs[evalᴛ38 + lf(ᴛ75, ᴛ76)]._<nint>(ᐧ);
    lflush(fmt.Sprintf("comma-ok assertion %d %v"u8, cn, cnok));
    var lsa = slice<nint>([0, 0]);
    var loks = slice<bool>([false, false]);
    var evalᴛ39 = lst();
    var (ᴛ77, ᴛ78) = lg();
    (lsa[evalᴛ39], cok) = lcm[lf(ᴛ77, ᴛ78), ꟷ];
    lflush(fmt.Sprintf("comma-ok left-side call %v %v"u8, lsa, cok));
    lchs[3].ᐸꟷ(9);
    var evalᴛ40 = lst();
    var evalᴛ41 = lst();
    var evalᴛ42 = lidx();
    var (ᴛ79, ᴛ80) = lg();
    (lsa[evalᴛ40], loks[evalᴛ41]) = ᐸꟷ(lchs[evalᴛ42 + lf(ᴛ79, ᴛ80)], ꟷ);
    lflush(fmt.Sprintf("comma-ok left-side calls %v %v"u8, lsa, loks));
    lchs[3].ᐸꟷ(9);
    var evalᴛ43 = lidx();
    var (ᴛ81, ᴛ82) = lg();
    var selᴛ2 = lchs[evalᴛ43 + lf(ᴛ81, ᴛ82)];
    switch (select(ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when selᴛ2.ꟷᐳ(out var sv): {
        lflush(fmt.Sprintf("select receive %d"u8, sv));
        break;
    }}
    var (ᴛ83, ᴛ84) = lg();
    var evalᴛ44 = lf(ᴛ83, ᴛ84);
    switch (evalᴛ44) {
    case 3: {
        lnote("three");
        break;
    }}

    lflush("switch tag");
    var evalᴛ45 = lh();
    var (ᴛ85, ᴛ86) = lg();
    var evalᴛ46 = evalᴛ45 == lf(ᴛ85, ᴛ86);
    switch (evalᴛ46) {
    case var ᴛ when ᴛ == true: {
        lnote("equal");
        break;
    }}

    lflush("switch tag with a left call");
    var (ᴛ87, ᴛ88) = lg();
    var evalᴛ47 = lstr(ᴛ87, ᴛ88);
    var exprᴛ3 = evalᴛ47;
    var matchᴛ1 = false;
    if (exprᴛ3 == "3"u8) {
        lnote("three");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && exprᴛ3 == "4"u8) { matchᴛ1 = true;
        lnote("four");
    }

    lflush("string switch tag with fallthrough");
    var (ᴛ89, ᴛ90) = lg();
    var evalᴛ48 = lwrap(ᴛ89, ᴛ90);
    switch (evalᴛ48.type()) {
    case nint lv: {
        lnote(fmt.Sprint("int ", lv));
        break;
    }
    case @string _:
    case bool _: {
        var lv = evalᴛ48;
        lnote(fmt.Sprint("other ", lv));
        break;
    }}
    lflush("type switch guard");
    var (ᴛ91, ᴛ92) = lg();
    var evalᴛ49 = lwrap(ᴛ91, ᴛ92);
    switch (evalᴛ49.type()) {
    case nint: {
        lnote("int");
        break;
    }}

    lflush("bare type switch");
    switch (ᐧ) {
    case {} when (lg() is var (ᴛ93, ᴛ94) && lf(ᴛ93, ᴛ94) == 4): {
        lnote("four");
        break;
    }
    case {} when ((lh()) is var evalᴛ50 && lg() is var (ᴛ95, ᴛ96) && evalᴛ50 + lf(ᴛ95, ᴛ96) == 6): {
        lnote("six");
        break;
    }}

    lflush("tagless pattern label");
    fmt.Println(x, y, z, a, b, p, n, r);

    func([GoFunc("printLeftCalls.func1")] () => {
        GoFrame ᒐ = default;
        try {
            defer([GoFunc("printLeftCalls.func1.1")] () => {
                lflush("left deferred");
            }, ref ᒐ);
            var evalᴛ51 = lh();
            var (ᴛ97, ᴛ98) = lg();
            defer(lk, evalᴛ51, lf(ᴛ97, ᴛ98), ref ᒐ);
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
