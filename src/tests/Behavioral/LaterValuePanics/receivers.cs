namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct part {
    internal nint n;
}

internal static void m(this ref part p, nint _) { fmt.Print("ran "); }
internal static nint r(this ref part p, nint x) { return x + 1; }
internal static void v(this part p, nint _) { fmt.Print("ran "); }
internal static void vv(this ref part p, params ꓸꓸꓸnint ʗp) { fmt.Print("ran "); }

partial struct inner {
    internal part part;
}

partial struct box {
    internal nint n;
    internal part part;
    internal inner @in;
    internal array<part> arr = new(3);
    internal slice<part> sl;
    internal ж<part> ptr;
}

partial struct outer {
    /*embed*/ internal part part;
}
partial struct outerPtr {
    /*embed*/ internal ж<part> part;
}
partial struct deep {
    /*embed*/ internal outer outer;
}
partial struct tail {
    /*embed*/ internal ж<outer> outer;
}
partial interface face {
    void m(nint _);
}

internal static nint say(@string s) {
    fmt.Print(s, " ");
    return 1;
}

internal static ж<box> mk() {
    say("mk");
    return default;
}

internal static tail mkOuter() {
    say("mk");
    return new tail(Ꮡ(new outer()));
}

internal static void use(Action<nint> _Δp0, nint _Δp1) { fmt.Print("used "); }
internal static void useP(ж<part> _Δp0, nint _Δp1) { fmt.Print("used "); }
internal static void drop(ref ж<box> p) { p = default; }

internal static ж<box> gw;

internal static void method(this ж<box> Ꮡw) { GoFrame ᒐ = default; try {
    ref var w = ref Ꮡw.DerefOrNull();

    defer([GoFunc("(*box).method.func1")] () => {
        fmt.Println("method", recover());
    }, ref ᒐ);
    var evalᴛ1 = say("f");
    w.part.m(evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*x*/ twice(ж<box> Ꮡw) { nint x = default; GoFrame ᒐ = default; try {
    ref var w = ref Ꮡw.DerefOrNull();

    defer([GoFunc("twice.func1")] () => {
        fmt.Println("twice", x, recover());
    }, ref ᒐ);
    x = 5;
    var evalᴛ1 = say("a");
    var evalᴛ2 = w.part.r(evalᴛ1);
    var evalᴛ3 = say("b");
    x = evalᴛ2 + w.@in.part.r(evalᴛ3);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return x; }

internal static void receivers() {
    ж<box> w = default;
    ж<outer> o = default;
    ж<deep> d = default;
    ж<outerPtr> op = default;
    face i = default;
    Action<nint> fn = default;
    ж<ж<box>> pp = default;
    ж<slice<part>> ps = default;
    ж<array<part>> pa = ж<array<part>>.NilBoxOfDims(3L);
    ref var loc = ref heap(new array<part>(3), out var Ꮡloc);
    var s = new slice<part>(3);
    nint k = 7;

    var wʗ1 = w;
    @try("field", [GoFunc("receivers.func1")] () => {
        var evalᴛ1 = say("f");
        wʗ1.Ꮡpart.m(evalᴛ1);
    });
    var wʗ2 = w;
    @try("field of field", [GoFunc("receivers.func2")] () => {
        var evalᴛ2 = say("f");
        wʗ2.Ꮡin.Ꮡpart.m(evalᴛ2);
    });
    var wʗ3 = w;
    @try("array element", [GoFunc("receivers.func3")] () => {
        var evalᴛ3 = say("f");
        wʗ3.arr[1].m(evalᴛ3);
    });
    var wʗ4 = w;
    @try("slice element", [GoFunc("receivers.func4")] () => {
        var evalᴛ4 = say("f");
        wʗ4.sl[1].m(evalᴛ4);
    });
    var wʗ5 = w;
    @try("pointer field", [GoFunc("receivers.func5")] () => {
        var evalᴛ5 = say("f");
        wʗ5.ptr.m(evalᴛ5);
    });
    var oʗ1 = o;
    @try("promoted", [GoFunc("receivers.func6")] () => {
        var evalᴛ6 = say("f");
        oʗ1.of(outer.Ꮡpart).m(evalᴛ6);
    });
    var dʗ1 = d;
    @try("promoted deep", [GoFunc("receivers.func7")] () => {
        var evalᴛ7 = say("f");
        dʗ1.of(deep.Ꮡpart).m(evalᴛ7);
    });
    var opʗ1 = op;
    @try("promoted through pointer", [GoFunc("receivers.func8")] () => {
        opʗ1.m(say("f"));
    });
    @try("nil embedded pointer", [GoFunc("receivers.func9")] () => {
        (Ꮡ(new outerPtr())).m(say("f"));
    });
    @try("value below a nil embedded pointer", [GoFunc("receivers.func10")] () => {
        var t = new tail();
        var evalᴛ8 = say("f");
        t.outer.of(outer.Ꮡpart).m(evalᴛ8);
    });
    var wʗ6 = w;
    @try("value method", [GoFunc("receivers.func11")] () => {
        var evalᴛ9 = say("f");
        wʗ6.part.v(evalᴛ9);
    });
    var oʗ2 = o;
    @try("value method promoted", [GoFunc("receivers.func12")] () => {
        var evalᴛ10 = say("f");
        oʗ2.v(evalᴛ10);
    });
    var iʗ1 = i;
    @try("nil interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("receivers.func13")] () => {
        iʗ1.m(say("f"));
    });
    var fnʗ1 = fn;
    @try("nil func", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("receivers.func14")] () => {
        fnʗ1(say("f"));
    });
    var ppʗ1 = pp;
    @try("double pointer", [GoFunc("receivers.func15")] () => {
        var evalᴛ11 = say("f");
        (ppʗ1.ValueSlot).Ꮡpart.m(evalᴛ11);
    });
    var sʗ1 = s;
    @try("index", [GoFunc("receivers.func16")] () => {
        var evalᴛ12 = say("f");
        sʗ1[k].m(evalᴛ12);
    });
    var sʗ2 = s;
    @try("index value method", [GoFunc("receivers.func17")] () => {
        var evalᴛ13 = say("f");
        sʗ2[k].v(evalᴛ13);
    });
    @try("index local array", [GoFunc("receivers.func18")] () => {
        var evalᴛ14 = say("f");
        Ꮡloc.Value[k].m(evalᴛ14);
    });
    var psʗ1 = ps;
    @try("pointer to slice", [GoFunc("receivers.func19")] () => {
        var evalᴛ15 = say("f");
        (psʗ1.ValueSlot)[1].m(evalᴛ15);
    });
    var paʗ1 = pa;
    @try("pointer to array", [GoFunc("receivers.func20")] () => {
        var evalᴛ16 = say("f");
        paʗ1.at<part>(1).m(evalᴛ16);
    });
    @try("package variable", [GoFunc("receivers.func21")] () => {
        var evalᴛ17 = say("f");
        gw.Ꮡpart.m(evalᴛ17);
    });
    var wʗ7 = w;
    @try("variadic", [GoFunc("receivers.func22")] () => {
        var evalᴛ18 = say("f");
        var evalᴛ19 = say("g");
        wʗ7.Ꮡpart.vv(evalᴛ18, evalᴛ19, 3);
    });
    var wʗ8 = w;
    @try("result", [GoFunc("receivers.func23")] () => {
        var evalᴛ20 = say("f");
        fmt.Println(wʗ8.Ꮡpart.r(evalᴛ20));
    });
    var wʗ9 = w;
    @try("nested", [GoFunc("receivers.func24")] () => {
        var evalᴛ21 = say("f");
        var evalᴛ22 = wʗ9.Ꮡin.Ꮡpart.r(evalᴛ21);
        wʗ9.Ꮡpart.m(evalᴛ22);
    });
    @try("call first", [GoFunc("receivers.func25")] () => {
        var evalᴛ23 = mk();
        var evalᴛ24 = say("f");
        evalᴛ23.Ꮡpart.m(evalᴛ24);
    });
    var wʗ10 = w;
    @try("receive", [GoFunc("receivers.func26")] () => { GoFrame ᒐ = default; try {
        var c = new channel<nint>(1);
        c.ᐸꟷ(1);
        var cʗ1 = c;
        defer([GoFunc("receivers.func26.1")] () => {
            fmt.Print(len(cʗ1), " left ");
        }, ref ᒐ);
        var evalᴛ25 = ᐸꟷ(c);
        wʗ10.Ꮡpart.m(evalᴛ25);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

    @try("value of a call", [GoFunc("receivers.func27")] () => {
        var evalᴛ26 = mkOuter();
        var evalᴛ27 = say("f");
        evalᴛ26.outer.of(outer.Ꮡpart).m(evalᴛ27);
    });
    @try("results of calls", [GoFunc("receivers.func28")] () => {
        var evalᴛ28 = mkOuter();
        var evalᴛ29 = say("f");
        var evalᴛ30 = evalᴛ28.outer.of(outer.Ꮡpart).r(evalᴛ29);
        var evalᴛ31 = mkOuter();
        var evalᴛ32 = say("g");
        fmt.Print(evalᴛ30, evalᴛ31.outer.of(outer.Ꮡpart).r(evalᴛ32), " ");
    });
    @try("asserted receiver", [GoFunc("receivers.func29")] () => {
        var evalᴛ33 = mkOuter();
        var evalᴛ34 = say("f");
        ((any)evalᴛ33)._<tail>().outer.of(outer.Ꮡpart).m(evalᴛ34);
    });
    @try("received receiver", [GoFunc("receivers.func30")] () => {
        var c = new channel<tail>(1);
        c.ᐸꟷ(mkOuter());
        var evalᴛ35 = ᐸꟷ(c);
        var evalᴛ36 = len(c);
        var evalᴛ37 = fmt.Sprint(evalᴛ36);
        var evalᴛ38 = say(evalᴛ37);
        (evalᴛ35).outer.of(outer.Ꮡpart).m(evalᴛ38);
    });
    @try("literal receiver", [GoFunc("receivers.func31")] () => {
        var evalᴛ39 = mkOuter();
        var evalᴛ40 = say("f");
        new tail(evalᴛ39.outer).outer.of(outer.Ꮡpart).m(evalᴛ40);
    });

    var wʗ11 = w;
    @try("defer", [GoFunc("receivers.func32")] () => { GoFrame ᒐ = default; try {
        var evalᴛ41 = say("f");
        var wʗ12 = wʗ11;
        defer(wʗ12.Ꮡpart.m, evalᴛ41, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var oʗ3 = o;
    @try("defer promoted", [GoFunc("receivers.func33")] () => { GoFrame ᒐ = default; try {
        var evalᴛ42 = say("f");
        var oʗ4 = oʗ3;
        defer(oʗ4.of(outer.Ꮡpart).m, evalᴛ42, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var wʗ13 = w;
    @try("defer value method", [GoFunc("receivers.func34")] () => { GoFrame ᒐ = default; try {
        var evalᴛ43 = say("f");
        var wʗ14 = wʗ13;
        defer((ᴛ0, ᴛ1) => ᴛ0.v(ᴛ1), wʗ14.part, evalᴛ43, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var sʗ3 = s;
    @try("defer index", [GoFunc("receivers.func35")] () => { GoFrame ᒐ = default; try {
        var evalᴛ44 = say("f");
        var sʗ4 = sʗ3;
        defer(Ꮡ(sʗ4, k).m, evalᴛ44, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var iʗ2 = i;
    @try("defer interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("receivers.func36")] () => { GoFrame ᒐ = default; try {
        var evalᴛ45 = say("f");
        var iʗ3 = iʗ2;
        defer(iʗ3.m, evalᴛ45, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("defer call first", [GoFunc("receivers.func37")] () => { GoFrame ᒐ = default; try {
        var evalᴛ46 = mk();
        var evalᴛ47 = say("f");
        defer(evalᴛ46.Ꮡpart.m, evalᴛ47, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var wʗ15 = w;
    @try("go", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("receivers.func38")] () => {
        var evalᴛ48 = say("f");
        var wʗ16 = wʗ15;
        goǃ(wʗ16.Ꮡpart.m, evalᴛ48);
        say("after");
    });

    var wʗ17 = w;
    @try("method value", [GoFunc("receivers.func39")] () => {
        var evalᴛ49 = say("f");
        use(wʗ17.Ꮡpart.m, evalᴛ49);
    });
    var sʗ5 = s;
    @try("method value index", [GoFunc("receivers.func40")] () => {
        var evalᴛ50 = say("f");
        use(Ꮡ(sʗ5, k).m, evalᴛ50);
    });
    var iʗ4 = i;
    @try("method value interface", [GoFunc("receivers.func41")] () => {
        var evalᴛ51 = say("f");
        use(iʗ4.m, evalᴛ51);
    });
    @try("method value of a value method", [GoFunc("receivers.func42")] () => {
        var evalᴛ52 = mkPart();
        var evalᴛ53 = say("f");
        var recvʗ1 = ~evalᴛ52;
        use([GoWrapper("part.v-fm")] (nint p1) => recvʗ1.v(p1), evalᴛ53);
    });
    @try("method value of a field of a result", [GoFunc("receivers.func43")] () => {
        var evalᴛ54 = mk();
        var evalᴛ55 = say("f");
        var recvʗ2 = evalᴛ54.part;
        use([GoWrapper("part.v-fm")] (nint p1) => recvʗ2.v(p1), evalᴛ55);
    });
    @try("defer value method of a result", [GoFunc("receivers.func44")] () => { GoFrame ᒐ = default; try {
        var evalᴛ56 = mkPart();
        var evalᴛ57 = say("f");
        defer((ᴛ0, ᴛ1) => ᴛ0.v(ᴛ1), (~evalᴛ56), evalᴛ57, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var wʗ18 = w;
    @try("address", [GoFunc("receivers.func45")] () => {
        var evalᴛ58 = say("f");
        useP(wʗ18.Ꮡpart, evalᴛ58);
    });
    var sʗ6 = s;
    @try("address index", [GoFunc("receivers.func46")] () => {
        var evalᴛ59 = say("f");
        useP(Ꮡ(sʗ6, k), evalᴛ59);
    });
    var paʗ2 = pa;
    @try("address pointer to array", [GoFunc("receivers.func47")] () => {
        var evalᴛ60 = say("f");
        useP(paʗ2.at<part>(1), evalᴛ60);
    });
    @try("address local array", [GoFunc("receivers.func48")] () => {
        var evalᴛ61 = say("f");
        useP(Ꮡloc.at<part>(k), evalᴛ61);
    });

    var wʗ19 = w;
    @try("if", [GoFunc("receivers.func49")] () => {
        var evalᴛ62 = say("f");
        if (wʗ19.Ꮡpart.r(evalᴛ62) == 1) {
            say("no");
        }
    });
    var wʗ20 = w;
    @try("and", [GoFunc("receivers.func50")] () => {
        if (say("x") == 1 && ((say("f")) is var evalᴛ63 && wʗ20.Ꮡpart.r(evalᴛ63) == 1)) {
            say("no");
        }
    });
    var wʗ21 = w;
    @try("for", [GoFunc("receivers.func51")] () => {
        for (;;) {
            var evalᴛ64 = say("f");
            if (!(wʗ21.Ꮡpart.r(evalᴛ64) == 1)) break;
            say("no");
        }
    });
    var wʗ22 = w;
    @try("switch", [GoFunc("receivers.func52")] () => {
        var evalᴛ65 = say("f");
        switch (wʗ22.Ꮡpart.r(evalᴛ65)) {
        case 1: {
            say("no");
            break;
        }}

    });
    var wʗ23 = w;
    @try("return", [GoFunc("receivers.func53")] () => {
        var wʗ24 = wʗ23;
        _ = func([GoFunc("receivers.func53.1")] nint () => {
            var evalᴛ66 = say("f");
            return wʗ24.Ꮡpart.r(evalᴛ66);
        })();
    });

    (((ж<box>)nil)).method();
    (Ꮡ(new box())).method();
    twice(nil);
    twice(Ꮡ(new box()));
    reached(w, Ꮡ(new box(n: 4)));
    afterMethod(nil);
    throughValue(o);
    throughStored(o);
    throughDeferred(o);
}

internal static ж<part> mkPart() {
    say("mk");
    return default;
}

internal static void throughValue(ж<outer> Ꮡo) { GoFrame ᒐ = default; try {
    ref var o = ref Ꮡo.DerefOrNull();

    defer([GoFunc("throughValue.func1")] () => {
        fmt.Println("value method of a parameter", recover());
    }, ref ᒐ);
    var evalᴛ1 = say("f");
    o.v(evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void throughStored(ж<outer> o) { GoFrame ᒐ = default; try {
    defer([GoFunc("throughStored.func1")] () => {
        fmt.Println("stored beside a call", recover());
    }, ref ᒐ);
    var evalᴛ1 = say("f");
    var recvʗ1 = o.of(outer.Ꮡpart);
    var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ1.m(p1);
    nint x = evalᴛ1;
    f(x);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void throughDeferred(ж<outer> o) { GoFrame ᒐ = default; try {
    defer([GoFunc("throughDeferred.func1")] () => {
        fmt.Println("deferred value method of a parameter", recover());
    }, ref ᒐ);
    var evalᴛ1 = say("f");
    defer((ᴛ0, ᴛ1) => ᴛ0.v(ᴛ1), o.Value.part, evalᴛ1, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void reached(ж<box> w, ж<box> q) {
    @try("not nil", [GoFunc("reached.func1")] () => {
        w.Value.n++;
        say("no");
        w.Value.part.m(say("no"));
    });
    @try("in a branch", [GoFunc("reached.func2")] () => {
        if (q.Value.n == 0) {
            w.Value.n++;
        }
        var evalᴛ1 = say("f");
        w.Value.part.m(evalᴛ1);
    });
    @try("behind an and", [GoFunc("reached.func3")] () => {
        if (w != nil && w.Value.n > 0) {
            say("no");
        }
        var evalᴛ2 = say("f");
        w.Value.part.m(evalᴛ2);
    });
    @try("in a loop that does not run", [GoFunc("reached.func4")] () => {
        for (nint i = 0; i < 0; i++) {
            w.Value.n++;
        }
        var evalᴛ3 = say("f");
        w.Value.part.m(evalᴛ3);
    });
    @try("behind a break", [GoFunc("reached.func5")] () => {
block:
        switch (ᐧ) {
        default: {
            if (q.Value.n == 4) {
                goto break_block;
            }
            w.Value.n++;
            break;
        }}

        break_block:;
        var evalᴛ4 = say("f");
        w.Value.part.m(evalᴛ4);
    });
    @try("behind a goto", [GoFunc("reached.func6")] () => {
        if (q.Value.n == 4) {
            goto end;
        }
        w.Value.n++;
end:
        var evalᴛ5 = say("f");
        w.Value.part.m(evalᴛ5);
    });
    @try("in a case", [GoFunc("reached.func7")] () => {
        switch (q.Value.n) {
        case 1: {
            w.Value.n++;
            break;
        }
        case 4: {
            var evalᴛ6 = say("f");
            w.Value.part.m(evalᴛ6);
            break;
        }}

    });
    @try("behind a constant", [GoFunc("reached.func8")] () => {
        say(fmt.Sprint(/* len(w.arr) */ (nint)3));
        foreach (var _ᴛ1 in range(/* w.arr */ 3)) {
            say("no");
            break;
        }
        var evalᴛ7 = say("f");
        w.Value.part.m(evalᴛ7);
    });
    @try("behind a range target", [GoFunc("reached.func9")] () => {
        foreach (var iᴛ1 in range(len(slice<nint>([])))) {
            w.Value.n = iᴛ1;
            say("no");
        }
        var evalᴛ8 = say("f");
        w.Value.part.m(evalᴛ8);
    });
    @try("in a func literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("reached.func10")] () => {
        [GoFunc("reached.func10.1")] void f() {
            w.Value.n++;
        }
        var evalᴛ9 = say("f");
        w.Value.part.m(evalᴛ9);
        f();
    });
    @try("assigned after", [GoFunc("reached.func11")] () => {
        var x = Ꮡ(new box());
        x.n++;
        x = default;
        var evalᴛ10 = say("f");
        x.Ꮡpart.m(evalᴛ10);
    });
    @try("assigned in a loop", [GoFunc("reached.func12")] () => {
        var x = Ꮡ(new box());
        for (nint i = 0; i < 2; i++) {
            x.n++;
            var evalᴛ11 = say("f");
            x.Ꮡpart.m(evalᴛ11);
            x = default;
        }
    });
    @try("assigned through a pointer", [GoFunc("reached.func13")] () => {
        ref var x = ref heap<ж<box>>(Ꮡ(new box()), out var Ꮡx);
        x.n++;
        drop(ref (Ꮡx).DerefOrNull());
        var evalᴛ12 = say("f");
        x.Ꮡpart.m(evalᴛ12);
    });
    @try("new value", [GoFunc("reached.func14")] () => {
        var x = Ꮡ(new box());
        var evalᴛ13 = say("f");
        x.Ꮡpart.m(evalᴛ13);
        var y = @new<box>();
        var evalᴛ14 = say("g");
        y.Ꮡin.Ꮡpart.m(evalᴛ14);
    });
    @try("used before", [GoFunc("reached.func15")] () => {
        q.Value.n++;
        var evalᴛ15 = say("f");
        q.Value.part.m(evalᴛ15);
        var evalᴛ16 = say("g");
        var evalᴛ17 = q.Value.@in.part.r(evalᴛ16);
        q.Value.arr[1].m(evalᴛ17);
    });
}

internal static void ok(this ref box w) { say("ok"); }

internal static void afterMethod(ж<box> Ꮡw) { GoFrame ᒐ = default; try {
    ref var w = ref Ꮡw.DerefOrNull();

    defer([GoFunc("afterMethod.func1")] () => {
        fmt.Println("after a method", recover());
    }, ref ᒐ);
    w.ok();
    var evalᴛ1 = say("f");
    w.part.m(evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
