namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct item {
    internal nint n;
}

internal static nint m(this ref item p, nint x) { return p.n * 10 + x; }
internal static nint v(this item p, nint x) { return p.n * 100 + x; }

partial interface source {
    nint m(nint _);
}
partial struct holder {
    internal nint n;
    internal item part;
    internal ж<item> p;
    internal source i;
}

internal static nint inc⁔(/*this*/ ref holder b) {
    b.n++;
    b.part.n++;
    return b.n;
}

internal static partial nint swap⁔(/*this*/ ref holder b) {
    b.p = Ꮡ(new item(7));
    b.i = new itemжsource(Ꮡ(new item(8)));
    b.n = 50;
    b.part = new item(9);
    return 1;
}

internal static @string note(@string s) {
    fmt.Print(s, " ");
    return s;
}

internal static ж<holder> mkb(ж<holder> b) {
    fmt.Print("mk ");
    return b;
}

internal static partial void use2(any a, any b) { show(a, b); }
internal static partial void use3(any a, any b, any c) { show(a, b, c); }

internal static partial void show(params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    foreach (var (_, a) in range(args)) {
        switch (a.type()) {
        case {} Δx when Δx._ᶠ<Func<nint, nint>>(out var x): {
            fmt.Print("func ", x(1), " ");
            break;
        }
        case ж<item> x: {
            fmt.Print("part ", x.n, " ");
            break;
        }
        default: {
            var x = a;
            fmt.Print(x, " ");
            break;
        }}
    }
}
internal static partial void showTyped(Func<nint, nint> g, any n) { show((g).OrTypedNilFunc(), n); }
internal static partial void showTyped3(Func<nint, nint> g, any h, any n) { show((g).OrTypedNilFunc(), h, n); }
internal static partial void mixed(any g, Func<nint, nint> h, any n) { show(g, (h).OrTypedNilFunc(), n); }
internal static partial void mixed4(any n, any g, Func<nint, nint> h, any k) { show(n, g, (h).OrTypedNilFunc(), k); }

partial struct twoAny {
    internal any a, b;
}

internal static ж<holder> fresh() { return Ꮡ(new holder(n: 1, part: new item(2), p: Ꮡ(new item(3)), i: new itemжsource(Ꮡ(new item(4))))); }

internal static partial void with(@string name, Action<ж<holder>> run) { GoFrame ᒐ = default; try {
    defer([GoFunc("with.func1")] () => {
        fmt.Println("|", name, recover());
    }, ref ᒐ);
    run(fresh());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<holder> shared = fresh();

internal static void boxedValues() {
    with("i.m", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func1")] (ж<holder> b) => {
        show(b.i.m, b.swap());
    });
    with("p.m", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func2")] (ж<holder> b) => {
        show(b.p.m, b.swap());
    });
    with("part.m", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func3")] (ж<holder> b) => {
        show(b.Ꮡpart.m, b.swap());
    });
    with("part.v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func4")] (ж<holder> b) => {
        var recvʗ1 = b.part;
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ1.v(p1), b.swap());
    });
    with("p.v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func5")] (ж<holder> b) => {
        var recvʗ2 = ~b.p;
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ2.v(p1), b.swap());
    });
    with("typed i.m", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func6")] (ж<holder> b) => {
        var evalᴛ1 = b.swap();
        showTyped(b.i.m, evalᴛ1);
    });
    with("typed p.m", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func7")] (ж<holder> b) => {
        var evalᴛ2 = b.swap();
        showTyped(b.p.m, evalᴛ2);
    });
    with("typed part.v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func8")] (ж<holder> b) => {
        var evalᴛ3 = b.swap();
        var recvʗ3 = b.part;
        showTyped([GoWrapper("item.v-fm")] (nint p1) => recvʗ3.v(p1), evalᴛ3);
    });
    with("typed p.v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func9")] (ж<holder> b) => {
        var evalᴛ4 = b.swap();
        var recvʗ4 = ~b.p;
        showTyped([GoWrapper("item.v-fm")] (nint p1) => recvʗ4.v(p1), evalᴛ4);
    });
    with("i.m n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func10")] (ж<holder> b) => {
        var evalᴛ5 = b.i.m;
        var evalᴛ6 = b.swap();
        show(evalᴛ5, b.n, evalᴛ6);
    });
    with("p.m n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func11")] (ж<holder> b) => {
        var evalᴛ7 = b.p.m;
        var evalᴛ8 = b.swap();
        show(evalᴛ7, b.n, evalᴛ8);
    });
    with("part.m n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func12")] (ж<holder> b) => {
        var evalᴛ9 = b.Ꮡpart.m;
        var evalᴛ10 = b.swap();
        show(evalᴛ9, b.n, evalᴛ10);
    });
    with("part.v n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func13")] (ж<holder> b) => {
        var recvʗ5 = b.part;
        var evalᴛ11 = b.swap();
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ5.v(p1), b.n, evalᴛ11);
    });
    with("p.v n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func14")] (ж<holder> b) => {
        var recvʗ6 = ~b.p;
        var evalᴛ12 = b.swap();
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ6.v(p1), b.n, evalᴛ12);
    });
    with("n i.m", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func15")] (ж<holder> b) => {
        var evalᴛ13 = b.i.m;
        var evalᴛ14 = b.swap();
        show(b.n, evalᴛ13, evalᴛ14);
    });
    with("n p.v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func16")] (ж<holder> b) => {
        var recvʗ7 = ~b.p;
        var evalᴛ15 = b.swap();
        show(b.n, [GoWrapper("item.v-fm")] (nint p1) => recvʗ7.v(p1), evalᴛ15);
    });
    with("i.m two", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func17")] (ж<holder> b) => {
        var evalᴛ16 = b.i.m;
        var evalᴛ17 = b.swap();
        var recvʗ8 = ~b.p;
        show(evalᴛ16, evalᴛ17, [GoWrapper("item.v-fm")] (nint p1) => recvʗ8.v(p1), b.inc());
    });
    with("part.v two", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func18")] (ж<holder> b) => {
        var recvʗ9 = b.part;
        var evalᴛ18 = b.inc();
        var recvʗ10 = b.part;
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ9.v(p1), evalᴛ18, [GoWrapper("item.v-fm")] (nint p1) => recvʗ10.v(p1), b.inc());
    });
    with("part.v two n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func19")] (ж<holder> b) => {
        var recvʗ11 = b.part;
        var evalᴛ19 = b.inc();
        var recvʗ12 = b.part;
        var evalᴛ20 = b.inc();
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ11.v(p1), evalᴛ19, b.n, [GoWrapper("item.v-fm")] (nint p1) => recvʗ12.v(p1), evalᴛ20);
    });
    with("fixed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func20")] (ж<holder> b) => {
        var evalᴛ21 = b.i.m;
        var evalᴛ22 = b.swap();
        use3(evalᴛ21, b.n, evalᴛ22);
    });
    with("fixed2", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func21")] (ж<holder> b) => {
        use2(b.p.m, b.swap());
    });
    with("lit", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func22")] (ж<holder> b) => {
        var evalᴛ23 = b.i.m;
        var evalᴛ24 = b.swap();
        show(slice<any>([evalᴛ23, b.n, evalᴛ24]).ꓸꓸꓸ);
    });
    with("twoAny", [GoFunc("boxedValues.func23")] (ж<holder> b) => {
        var x = new twoAny(b.i.m, b.swap());
        show(x.a, x.b);
    });
    with("mixed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func24")] (ж<holder> b) => {
        var evalᴛ25 = b.i.m;
        var evalᴛ26 = b.swap();
        mixed(evalᴛ25, b.i.m, evalᴛ26);
    });
    with("mixed v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func25")] (ж<holder> b) => {
        var recvʗ13 = ~b.p;
        var evalᴛ27 = b.swap();
        var recvʗ14 = ~b.p;
        mixed([GoWrapper("item.v-fm")] (nint p1) => recvʗ13.v(p1), [GoWrapper("item.v-fm")] (nint p1) => recvʗ14.v(p1), evalᴛ27);
    });
    with("mixed part.v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func26")] (ж<holder> b) => {
        var recvʗ15 = b.part;
        var evalᴛ28 = b.swap();
        var recvʗ16 = b.part;
        mixed([GoWrapper("item.v-fm")] (nint p1) => recvʗ15.v(p1), [GoWrapper("item.v-fm")] (nint p1) => recvʗ16.v(p1), evalᴛ28);
    });
    with("typed3", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func27")] (ж<holder> b) => {
        var evalᴛ29 = b.i.m;
        var evalᴛ30 = b.swap();
        showTyped3(b.i.m, evalᴛ29, evalᴛ30);
    });
    with("typed3 v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func28")] (ж<holder> b) => {
        var recvʗ17 = b.part;
        var evalᴛ31 = b.swap();
        var recvʗ18 = b.part;
        showTyped3([GoWrapper("item.v-fm")] (nint p1) => recvʗ18.v(p1), [GoWrapper("item.v-fm")] (nint p1) => recvʗ17.v(p1), evalᴛ31);
    });
    with("mixed4", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func29")] (ж<holder> b) => {
        var evalᴛ32 = b.inc();
        var recvʗ19 = b.part;
        var evalᴛ33 = b.swap();
        var recvʗ20 = b.part;
        mixed4(evalᴛ32, [GoWrapper("item.v-fm")] (nint p1) => recvʗ19.v(p1), [GoWrapper("item.v-fm")] (nint p1) => recvʗ20.v(p1), evalᴛ33);
    });
    with("mk", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func30")] (ж<holder> b) => {
        show(mkb(b).i.m, b.swap());
    });
    with("mk v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func31")] (ж<holder> b) => {
        var recvʗ21 = mkb(b).part;
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ21.v(p1), b.swap());
    });
    with("mk n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func32")] (ж<holder> b) => {
        var evalᴛ34 = mkb(b);
        var evalᴛ35 = evalᴛ34.i.m;
        var evalᴛ36 = b.swap();
        show(evalᴛ35, b.n, evalᴛ36);
    });
    with("mk v n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func33")] (ж<holder> b) => {
        var evalᴛ37 = mkb(b);
        var recvʗ22 = ~evalᴛ37.p;
        var evalᴛ38 = b.swap();
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ22.v(p1), b.n, evalᴛ38);
    });
    with("after", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func34")] (ж<holder> b) => {
        var evalᴛ39 = b.swap();
        var evalᴛ40 = b.i.m;
        var recvʗ23 = ~b.p;
        show(evalᴛ39, evalᴛ40, [GoWrapper("item.v-fm")] (nint p1) => recvʗ23.v(p1));
    });
    with("addr n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func35")] (ж<holder> b) => {
        var evalᴛ41 = b.Ꮡpart;
        var evalᴛ42 = b.swap();
        show(evalᴛ41, b.n, evalᴛ42);
    });
    with("addr p", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func36")] (ж<holder> b) => {
        ref var q = ref heap<ж<holder>>(b, out var Ꮡq);
        [GoFunc("boxedValues.func36.1")] nint h() {
            Ꮡq.ValueSlot = fresh();
            Ꮡq.ValueSlot.part.n = 77;
            return 1;
        }
        show(Ꮡq.ValueSlot.Ꮡpart, h());
        show(Ꮡq.ValueSlot.Ꮡpart.m, h());
    });
    with("local i", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func37")] (ж<holder> b) => {
        ref var i = ref heap<source>(b.i, out var Ꮡi);
        [GoFunc("boxedValues.func37.1")] nint h() {
            Ꮡi.ValueSlot = new itemжsource(Ꮡ(new item(66)));
            return 1;
        }
        show(Ꮡi.ValueSlot.m, h());
        var evalᴛ43 = h();
        showTyped(Ꮡi.ValueSlot.m, evalᴛ43);
        var evalᴛ44 = Ꮡi.ValueSlot.m;
        var evalᴛ45 = h();
        show(evalᴛ44, b.n, evalᴛ45);
    });
    with("local i again", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func38")] (ж<holder> b) => {
        ref var i = ref heap<source>(b.i, out var Ꮡi);
        [GoFunc("boxedValues.func38.1")] nint h() {
            Ꮡi.ValueSlot = new itemжsource(Ꮡ(new item(66)));
            return 1;
        }
        var evalᴛ46 = h();
        showTyped(Ꮡi.ValueSlot.m, evalᴛ46);
    });
    with("local p", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func39")] (ж<holder> b) => {
        ref var p = ref heap<ж<item>>(b.p, out var Ꮡp);
        [GoFunc("boxedValues.func39.1")] nint h() {
            Ꮡp.ValueSlot = Ꮡ(new item(66));
            return 1;
        }
        show(Ꮡp.ValueSlot.m, h());
        var recvʗ24 = ~Ꮡp.ValueSlot;
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ24.v(p1), h());
    });
    with("local p v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func40")] (ж<holder> b) => {
        ref var p = ref heap<ж<item>>(b.p, out var Ꮡp);
        [GoFunc("boxedValues.func40.1")] nint h() {
            Ꮡp.ValueSlot = Ꮡ(new item(66));
            return 1;
        }
        var recvʗ25 = ~Ꮡp.ValueSlot;
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ25.v(p1), h());
    });
    with("local p v typed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func41")] (ж<holder> b) => {
        ref var p = ref heap<ж<item>>(b.p, out var Ꮡp);
        [GoFunc("boxedValues.func41.1")] nint h() {
            Ꮡp.ValueSlot = Ꮡ(new item(66));
            return 1;
        }
        var evalᴛ47 = h();
        var recvʗ26 = ~Ꮡp.ValueSlot;
        showTyped([GoWrapper("item.v-fm")] (nint p1) => recvʗ26.v(p1), evalᴛ47);
    });
    with("local part", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func42")] (ж<holder> b) => {
        ref var p = ref heap<item>(b.part, out var Ꮡp);
        [GoFunc("boxedValues.func42.1")] nint h() {
            Ꮡp.Value = new item(66);
            return 1;
        }
        var pʗ1 = Ꮡp.Value;
        show([GoWrapper("item.v-fm")] (nint p1) => pʗ1.v(p1), h());
        show(Ꮡp.m, h());
    });
    with("conv", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func43")] (ж<holder> b) => {
        show((any)b.i.m, b.swap());
    });
    with("conv func", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func44")] (ж<holder> b) => {
        show(((Func<nint, nint>)(b.i.m)).OrTypedNilFunc(), b.swap());
    });
    with("assign", [GoFunc("boxedValues.func45")] (ж<holder> b) => {
        any x = default, y = default;
        (x, y) = (b.i.m, b.swap());
        show(x, y);
    });
    with("assign v", [GoFunc("boxedValues.func46")] (ж<holder> b) => {
        any x = default, y = default;
        var recvʗ27 = b.part;
        (x, y) = ([GoWrapper("item.v-fm")] (nint p1) => recvʗ27.v(p1), b.swap());
        show(x, y);
    });
    with("assign p v", [GoFunc("boxedValues.func47")] (ж<holder> b) => {
        any x = default, y = default;
        var recvʗ28 = ~b.p;
        (x, y) = ([GoWrapper("item.v-fm")] (nint p1) => recvʗ28.v(p1), b.swap());
        show(x, y);
    });
    with("decl", [GoFunc("boxedValues.func48")] (ж<holder> b) => {

        var recvʗ29 = ~b.p;
        any x = [GoWrapper("item.v-fm")] (nint p1) => recvʗ29.v(p1);
        any y = b.swap();
        show(x, y);
    });
    with("decl i", [GoFunc("boxedValues.func49")] (ж<holder> b) => {
        any x = b.i.m, y = b.swap();
        show(x, y);
    });
    with("define", [GoFunc("boxedValues.func50")] (ж<holder> b) => {
        var evalᴛ48 = b.swap();
        var recvʗ30 = b.part;
        var x = [GoWrapper("item.v-fm")] (nint p1) => recvʗ30.v(p1);
        nint y = evalᴛ48;
        show((x).OrTypedNilFunc(), y);
    });
    with("return", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func51")] (ж<holder> b) => {
        var (ᴛ1, ᴛ2) = func([GoFunc("boxedValues.func51.1")] (any, any) () => {
            return (b.i.m, b.swap());
        })();
        show(ᴛ1, ᴛ2);
    });
    with("return v", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func52")] (ж<holder> b) => {
        var (ᴛ3, ᴛ4) = func([GoFunc("boxedValues.func52.1")] (any, any) () => {
            var recvʗ31 = b.part;
            return ([GoWrapper("item.v-fm")] (nint p1) => recvʗ31.v(p1), b.swap());
        })();
        show(ᴛ3, ᴛ4);
    });
    with("return v typed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func53")] (ж<holder> b) => {
        var (ᴛ5, ᴛ6) = func([GoFunc("boxedValues.func53.1")] (Func<nint, nint>, any) () => {
            var evalᴛ49 = b.swap();
            var recvʗ32 = b.part;
            return ([GoWrapper("item.v-fm")] (nint p1) => recvʗ32.v(p1), evalᴛ49);
        })();
        show((ᴛ5).OrTypedNilFunc(), ᴛ6);
    });
    with("and", [GoFunc("boxedValues.func54")] (ж<holder> b) => {
        fmt.Print(fmt.Sprint(b.n) == "1"u8 && len(slice<any>([b.i.m, b.swap()])) == 2, b.n);
    });
    with("global", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func55")] (ж<holder> b) => {
        show(shared.i.m, shared.swap());
    });
    with("global v", [GoFunc("boxedValues.func56")] (ж<holder> b) => {
        shared = fresh();
        var recvʗ33 = shared.part;
        var evalᴛ50 = shared.swap();
        show([GoWrapper("item.v-fm")] (nint p1) => recvʗ33.v(p1), shared.n, evalᴛ50);
    });
    with("defer", [GoFunc("boxedValues.func57")] (ж<holder> b) => { GoFrame ᒐ = default; try {
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2), b.i.m, b.swap(), ref ᒐ);
        note("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    with("defer v", [GoFunc("boxedValues.func58")] (ж<holder> b) => { GoFrame ᒐ = default; try {
        var recvʗ34 = b.part;
        var evalᴛ51 = b.swap();
        defer((ᴛ1, ᴛ2, ᴛ3) => show(ᴛ1, ᴛ2, ᴛ3), [GoWrapper("item.v-fm")] (nint p1) => recvʗ34.v(p1), b.n, evalᴛ51, ref ᒐ);
        note("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    with("map", [GoFunc("boxedValues.func59")] (ж<holder> b) => {
        var m = new map<@string, any>{["a"] = b.i.m, ["b"] = b.swap()};
        show(m["a"], m["b"]);
    });
    with("map v", [GoFunc("boxedValues.func60")] (ж<holder> b) => {
        var recvʗ35 = b.part;
        var evalᴛ52 = b.swap();
        var recvʗ36 = b.part;
        var m = new map<@string, any>{["a"] = [GoWrapper("item.v-fm")] (nint p1) => recvʗ35.v(p1), ["b"] = evalᴛ52, ["c"] = [GoWrapper("item.v-fm")] (nint p1) => recvʗ36.v(p1)};
        show(m["a"], m["b"], m["c"]);
    });
    with("map i key", [GoFunc("boxedValues.func61")] (ж<holder> b) => {
        var m = new map<@string, any>{[note("a")] = b.i.m, [note("b")] = b.swap(), [note("c")] = b.i.m};
        show(m["a"], m["b"], m["c"]);
    });
    with("append", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func62")] (ж<holder> b) => {
        show(append(slice<any>([]), (any)(b.i.m), (any)(b.swap())).ꓸꓸꓸ);
    });
    with("append n", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func63")] (ж<holder> b) => {
        var recvʗ37 = b.part;
        var evalᴛ53 = b.swap();
        show(append(slice<any>([]), (any)([GoWrapper("item.v-fm")] (nint p1) => recvʗ37.v(p1)), (any)(b.n), (any)(evalᴛ53)).ꓸꓸꓸ);
    });
    with("chan", [GoFunc("boxedValues.func64")] (ж<holder> b) => {
        var c = new channel<nint>(2);
        c.ᐸꟷ(5);
        var evalᴛ54 = b.i.m;
        var evalᴛ55 = ᐸꟷ(c);
        var evalᴛ56 = b.swap();
        show(evalᴛ54, b.n, evalᴛ55, evalᴛ56);
    });
    with("nested", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedValues.func65")] (ж<holder> b) => {
        var evalᴛ57 = b.i.m;
        var evalᴛ58 = b.swap();
        show(evalᴛ57, fmt.Sprint(b.n, evalᴛ58));
    });
}

} // end main_package
