namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using lib = PromotedNilEmbedded.lib_package;
using PromotedNilEmbedded;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct part {
    internal nint n;
}

internal static void m(this ref part p, nint _) { fmt.Print("ran "); }
internal static void q(this ref part p) { fmt.Print("quiet "); }

internal static nint add(this ref part p, nint k) {
    p.n += k;
    return p.n;
}

internal static bool isNil(this ж<part> Ꮡp) { return Ꮡp == nil; }
internal static void v(this part p, nint _) { fmt.Print("ran "); }

partial struct outer {
    /*embed*/ internal part part;
}

partial struct below {
    internal nint k;
    /*embed*/ internal outer outer;
}

partial struct gen<T> {
    internal T t;
    /*embed*/ internal part part;
}

partial struct viaPtr {
    /*embed*/ internal ж<outer> outer;
}

partial struct viaTwo {
    /*embed*/ internal ж<viaPtr> viaPtr;
}

internal static viaPtr mkVia() {
    say("mk");
    return new viaPtr();
}

internal static partial void deref(ж<outer> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    var recvʗ1 = Ꮡo.of(outer.Ꮡpart);
    var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ1.m(p1);
    Ꮡo = Ꮡ(new outer()); o = ref Ꮡo.DerefOrNull();
    say("bound");
    f(o.n);
}

partial struct hold {
    internal Action<nint> f;
}

partial struct wraps {
    /*embed*/ public PromotedNilEmbedded.lib_package.Outer Outer;
}

internal static Action<nint> own(this ж<outer> Ꮡo) { return Ꮡo.of(outer.Ꮡpart).m; }

internal static Action<nint> ownAfterUse(this ж<outer> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    o.n++;
    return Ꮡo.m;
}

internal static partial void bind(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("bind.func1")] () => {
        fmt.Println(name, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void use(Action<nint> _) { fmt.Print("used "); }
internal static void use2(Action<nint> _Δp0, nint _Δp1) { fmt.Print("used "); }

internal static nint say(@string s) {
    fmt.Print(s, " ");
    return 1;
}

internal static Action<nint> get(ж<outer> o) { return o.of(outer.Ꮡpart).m; }
internal static Action<nint> /*f*/ set(ж<outer> o) {
    Action<nint> f = default;

    var recvʗ1 = o.of(outer.Ꮡpart);
    f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ1.m(p1);
    return f;
}
internal static Action<nint> getGen<T>(ж<gen<T>> g) { return g.of(gen<T>.Ꮡpart).m; }

internal static ж<outer> mk() {
    say("mk");
    return default;
}

internal static ж<outer> pkgOuter;
internal static ж<outer> pkgFine = Ꮡ(new outer(new part(40)));
internal static Func<nint, nint> pkgAdd = pkgFine.of(outer.Ꮡpart).add;

internal static partial void promotedMethodValues() {
    ж<outer> o = default;
    ж<below> d = default;
    ж<gen<@string>> g = default;
    ж<ж<outer>> pp = default;
    ж<part> p = default;
    var os = slice<ж<outer>>([default]);
    var m = new map<@string, ж<outer>>{};

    var oʗ1 = o;
    bind("define", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedMethodValues.func1")] () => {
        var recvʗ1 = oʗ1.of(outer.Ꮡpart);
        
        var oʗ2 = oʗ1;
        var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ1.m(p1);
        say("bound");
        f(1);
    });
    var oʗ3 = o;
    bind("var", [GoFunc("promotedMethodValues.func2")] () => {
        Action<nint> f = oʗ3.of(outer.Ꮡpart).m;
        say("bound");
        _ = f;
    });
    var oʗ4 = o;
    bind("assign", [GoFunc("promotedMethodValues.func3")] () => {
        Action<nint> f = default;
        var oʗ5 = oʗ4;
        
        var recvʗ2 = oʗ4.of(outer.Ꮡpart);
        f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ2.m(p1);
        say("bound");
        _ = f;
    });
    var oʗ6 = o;
    bind("blank", [GoFunc("promotedMethodValues.func4")] () => {
        var recvʗ3 = oʗ6.of(outer.Ꮡpart);
        
        var oʗ7 = oʗ6;
        _ = (Action<nint>)([GoWrapper("(*part).m-fm")] (nint p1) => recvʗ3.m(p1));
        say("bound");
    });
    var oʗ8 = o;
    bind("two", [GoFunc("promotedMethodValues.func5")] () => {
        var recvʗ4 = oʗ8.of(outer.Ꮡpart);
        var recvʗ5 = oʗ8.of(outer.Ꮡpart);
        
        var oʗ9 = oʗ8;
        var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ4.m(p1);
        
        var oʗ10 = oʗ8;
        var h = [GoWrapper("(*part).q-fm")] () => recvʗ5.q();
        say("bound");
        _ = f;
        _ = h;
    });
    var oʗ11 = o;
    bind("argument", [GoFunc("promotedMethodValues.func6")] () => {
        use(oʗ11.of(outer.Ꮡpart).m);
    });
    var oʗ12 = o;
    bind("argument and call", [GoFunc("promotedMethodValues.func7")] () => {
        var evalᴛ1 = say("f");
        use2(oʗ12.of(outer.Ꮡpart).m, evalᴛ1);
    });
    var oʗ13 = o;
    bind("call and define", [GoFunc("promotedMethodValues.func8")] () => {
        var evalᴛ2 = say("f");
        var recvʗ6 = oʗ13.of(outer.Ꮡpart);
        nint x = evalᴛ2;
        
        var oʗ14 = oʗ13;
        var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ6.m(p1);
        say("bound");
        _ = x;
        _ = f;
    });
    var oʗ15 = o;
    bind("result", [GoFunc("promotedMethodValues.func9")] () => {
        var f = get(oʗ15);
        say("bound");
        _ = f;
    });
    var oʗ16 = o;
    bind("named result", [GoFunc("promotedMethodValues.func10")] () => {
        var f = set(oʗ16);
        say("bound");
        _ = f;
    });
    var oʗ17 = o;
    bind("own method", [GoFunc("promotedMethodValues.func11")] () => {
        var f = oʗ17.own();
        say("bound");
        _ = f;
    });
    var oʗ18 = o;
    bind("field", [GoFunc("promotedMethodValues.func12")] () => {
        var h = new hold(oʗ18.of(outer.Ꮡpart).m);
        say("bound");
        _ = h;
    });
    var oʗ19 = o;
    bind("element", [GoFunc("promotedMethodValues.func13")] () => {
        var h = slice<Action<nint>>([oʗ19.of(outer.Ꮡpart).m]);
        say("bound");
        _ = h;
    });
    var oʗ20 = o;
    bind("map value", [GoFunc("promotedMethodValues.func14")] () => {
        var h = new map<nint, Action<nint>>{[1] = oʗ20.of(outer.Ꮡpart).m};
        say("bound");
        _ = h;
    });
    var oʗ21 = o;
    bind("interface", [GoFunc("promotedMethodValues.func15")] () => {
        any h = oʗ21.of(outer.Ꮡpart).m;
        say("bound");
        _ = h;
    });
    var oʗ22 = o;
    bind("send", [GoFunc("promotedMethodValues.func16")] () => {
        var c = new channel<Action<nint>>(1);
        c.ᐸꟷ(oʗ22.of(outer.Ꮡpart).m);
        say("bound");
    });
    var oʗ23 = o;
    bind("if", [GoFunc("promotedMethodValues.func17")] () => {
        {
            var recvʗ7 = oʗ23.of(outer.Ꮡpart);
            
            var oʗ24 = oʗ23;
            var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ7.m(p1); if (f != nil) {
                say("bound");
            }
        }
    });
    var oʗ25 = o;
    bind("compare", [GoFunc("promotedMethodValues.func18")] () => {
        fmt.Print(((Action<nint>)(oʗ25.of(outer.Ꮡpart).m)) == nil, " ");
    });
    var oʗ26 = o;
    bind("and", [GoFunc("promotedMethodValues.func19")] () => {
        if (say("x") == 1 && ((Action<nint>)(oʗ26.of(outer.Ꮡpart).m)) != nil) {
            say("bound");
        }
    });
    var dʗ1 = d;
    bind("deep", [GoFunc("promotedMethodValues.func20")] () => {
        use(dʗ1.of(below.Ꮡouter).of(outer.Ꮡpart).m);
    });
    var dʗ2 = d;
    bind("deep field", [GoFunc("promotedMethodValues.func21")] () => {
        use(dʗ2.Ꮡouter.m);
    });
    var dʗ3 = d;
    bind("deep define", [GoFunc("promotedMethodValues.func22")] () => {
        var recvʗ8 = dʗ3.of(below.Ꮡouter).of(outer.Ꮡpart);
        
        var dʗ4 = dʗ3;
        var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ8.m(p1);
        say("bound");
        _ = f;
    });
    var gʗ1 = g;
    bind("generic", [GoFunc("promotedMethodValues.func23")] () => {
        use(gʗ1.of(gen<@string>.Ꮡpart).m);
    });
    var gʗ2 = g;
    bind("generic func", [GoFunc("promotedMethodValues.func24")] () => {
        var f = getGen(gʗ2);
        say("bound");
        _ = f;
    });
    var oʗ27 = o;
    bind("value method", [GoFunc("promotedMethodValues.func25")] () => {
        var recvʗ9 = oʗ27.Value.part;
        use([GoWrapper("part.v-fm")] (nint p1) => recvʗ9.v(p1));
    });
    var osʗ1 = os;
    bind("slice element", [GoFunc("promotedMethodValues.func26")] () => {
        use(osʗ1[0].of(outer.Ꮡpart).m);
    });
    var mʗ1 = m;
    bind("map element", [GoFunc("promotedMethodValues.func27")] () => {
        use(mʗ1["x"].of(outer.Ꮡpart).m);
    });
    var mʗ2 = m;
    bind("map element define", [GoFunc("promotedMethodValues.func28")] () => {
        var recvʗ10 = mʗ2["x"].of(outer.Ꮡpart);
        var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ10.m(p1);
        say("bound");
        _ = f;
    });
    var ppʗ1 = pp;
    bind("double pointer", [GoFunc("promotedMethodValues.func29")] () => {
        use((ppʗ1.ValueSlot).of(outer.Ꮡpart).m);
    });
    bind("call", [GoFunc("promotedMethodValues.func30")] () => {
        use(mk().of(outer.Ꮡpart).m);
    });
    bind("call define", [GoFunc("promotedMethodValues.func31")] () => {
        var recvʗ11 = mk().of(outer.Ꮡpart);
        var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ11.m(p1);
        say("bound");
        _ = f;
    });
    bind("package variable", [GoFunc("promotedMethodValues.func32")] () => {
        use(pkgOuter.of(outer.Ꮡpart).m);
    });
    var oʗ28 = o;
    bind("defer argument", [GoFunc("promotedMethodValues.func33")] () => { GoFrame ᒐ = default; try {
        defer(use, oʗ28.of(outer.Ꮡpart).m, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var oʗ29 = o;
    bind("go argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedMethodValues.func34")] () => {
        goǃ(use, oʗ29.of(outer.Ꮡpart).m);
        say("after");
    });
    var oʗ30 = o;
    bind("defer", [GoFunc("promotedMethodValues.func35")] () => { GoFrame ᒐ = default; try {
        var oʗ31 = oʗ30;
        defer(oʗ31.of(outer.Ꮡpart).m, (nint)1, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    bind("through a pointer", [GoFunc("promotedMethodValues.func36")] () => {
        var v = new viaPtr();
        var recvʗ12 = v.outer.of(outer.Ꮡpart);
        use(recvʗ12.m);
    });
    bind("define through a pointer", [GoFunc("promotedMethodValues.func37")] () => {
        var v = new viaPtr();
        var recvʗ13 = v.outer.of(outer.Ꮡpart);
        var f = recvʗ13.m;
        say("bound");
        _ = f;
    });
    bind("pointer to a pointer", [GoFunc("promotedMethodValues.func38")] () => {
        ж<viaPtr> v = default;
        use(v.Value.outer.of(outer.Ꮡpart).m);
    });
    bind("two pointers", [GoFunc("promotedMethodValues.func39")] () => {
        var v = Ꮡ(new viaTwo(Ꮡ(new viaPtr())));
        var recvʗ14 = v.Value.viaPtr.Value.outer.of(outer.Ꮡpart);
        
        var vʗ1 = v;
        var f = [GoWrapper("(*part).m-fm")] (nint p1) => recvʗ14.m(p1);
        say("bound");
        _ = f;
    });
    bind("defer through a pointer", [GoFunc("promotedMethodValues.func40")] () => { GoFrame ᒐ = default; try {
        ref var v = ref heap<viaPtr>(new viaPtr(), out var Ꮡv);
        var evalᴛ3 = say("f");
        var vʗ2 = v;
        defer(vʗ2.outer.of(outer.Ꮡpart).m, evalᴛ3, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    bind("go through a pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedMethodValues.func41")] () => {
        ref var v = ref heap<viaPtr>(new viaPtr(), out var Ꮡv);
        var evalᴛ4 = say("f");
        var vʗ3 = v;
        goǃ(vʗ3.outer.of(outer.Ꮡpart).m, evalᴛ4);
        say("after");
    });
    bind("defer a call", [GoFunc("promotedMethodValues.func42")] () => { GoFrame ᒐ = default; try {
        var evalᴛ5 = mk();
        var evalᴛ6 = say("f");
        defer(evalᴛ5.of(outer.Ꮡpart).m, evalᴛ6, ref ᒐ);
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    bind("call of a call", [GoFunc("promotedMethodValues.func43")] () => {
        var evalᴛ7 = mkVia();
        var evalᴛ8 = say("f");
        evalᴛ7.outer.of(outer.Ꮡpart).m(evalᴛ8);
    });
    bind("value of a call", [GoFunc("promotedMethodValues.func44")] () => {
        var evalᴛ9 = mkVia();
        var evalᴛ10 = say("f");
        var recvʗ15 = evalᴛ9.outer.of(outer.Ꮡpart);
        use2(recvʗ15.m, evalᴛ10);
    });
    var oʗ32 = o;
    bind("defer on a variable that changes", [GoFunc("promotedMethodValues.func45")] () => { GoFrame ᒐ = default; try {
        var v = oʗ32;
        var evalᴛ11 = say("f");
        var vʗ4 = v;
        defer(vʗ4.of(outer.Ꮡpart).m, evalᴛ11, ref ᒐ);
        v = Ꮡ(new outer());
        say("after");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    bind("deref parameter", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedMethodValues.func46")] () => {
        deref(nil);
    });
    bind("library", [GoFunc("promotedMethodValues.func47")] () => {
        ж<lib.Outer> l = default;
        var recvʗ16 = l.of(lib.Outer.ᏑPart);
        
        var lʗ1 = l;
        var f = [GoWrapper("(*Part).M-fm", "go2cs/PromotedNilEmbedded/lib")] (nint p1) => recvʗ16.M(p1);
        say("bound");
        _ = f;
    });
    bind("library embed", [GoFunc("promotedMethodValues.func48")] () => {
        ж<wraps> l = default;
        var recvʗ17 = l.of(wraps.ᏑOuter).of(lib.Outer.ᏑPart);
        
        var lʗ2 = l;
        var f = [GoWrapper("(*Part).M-fm", "go2cs/PromotedNilEmbedded/lib")] (nint p1) => recvʗ17.M(p1);
        say("bound");
        _ = f;
    });
    var oʗ33 = o;
    bind("method expression", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedMethodValues.func49")] () => {
        
        var f = ((Action<ж<outer>, nint>)(mainᴛouterᴛpkg.m));
        say("bound");
        f(oʗ33, 1);
    });

    var pʗ1 = p;
    bind("own pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedMethodValues.func50")] () => {
        
        var pʗ2 = pʗ1;
        var f = [GoWrapper("(*part).isNil-fm")] () => pʗ2.isNil();
        fmt.Print(f(), " ");
    });
    var pʗ3 = p;
    bind("quiet", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedMethodValues.func51")] () => {
        
        var pʗ4 = pʗ3;
        var f = [GoWrapper("(*part).q-fm")] () => pʗ4.q();
        f();
    });

    var fine = Ꮡ(new outer(new part(1)));
    var recvʗ18 = fine.of(outer.Ꮡpart);
    
    var fineʗ1 = fine;
    var add = [GoWrapper("(*part).add-fm")] (nint p1) => recvʗ18.add(p1);
    var keep = fine;
    fine = Ꮡ(new outer(new part(100)));
    fmt.Println(add(2), keep.n, fine.n);
    var recvʗ19 = fine.of(outer.Ꮡpart);
    
    var fineʗ2 = fine;
    var add2 = [GoWrapper("(*part).add-fm")] (nint p1) => recvʗ19.add(p1);
    fine.part = new part(7);
    fmt.Println(add2(1), fine.n);
    var dd = Ꮡ(new below(outer: new outer(new part(3))));
    var fs = slice<Func<nint, nint>>([dd.add, dd.Ꮡouter.add, dd.Ꮡouter.Ꮡpart.add]);
    foreach (var (_, f) in range(fs)) {
        f(1);
    }
    fmt.Println(dd.n);
    var gg = Ꮡ(new gen<nint>());
    
    var ggʗ1 = gg;
    var gadd = [GoWrapper("(*part).add-fm")] (nint p1) => ggʗ1.add(p1);
    gadd(4);
    fmt.Println(gg.n);
    fmt.Println(pkgAdd(2), pkgFine.n);
    var o2 = Ꮡ(new outer());
    o2.ownAfterUse()(1);
    fmt.Println(o2.n);
    ref var lo = ref heap(new lib.Outer(), out var Ꮡlo);
    var recvʗ20 = (Ꮡlo).of(lib.Outer.ᏑPart);
    var inc = [GoWrapper("(*Part).Add-fm", "go2cs/PromotedNilEmbedded/lib")] () => recvʗ20.Add();
    inc();
    inc();
    fmt.Println(lo.N);
    ref var lc = ref heap(new lib.Closed(), out var Ꮡlc);
    var recvʗ21 = (Ꮡlc);
    inc = [GoWrapper("(*Part).Add-fm", "go2cs/PromotedNilEmbedded/lib")] () => recvʗ21.Add();
    inc();
    fmt.Println(lc.N);
    @string name = runtime.FuncForPC(reflect.ValueOf(fine.of(outer.Ꮡpart).m).Pointer()).Name();
    fmt.Println(name, fmt.Sprintf("%T"u8, fine.of(outer.Ꮡpart).add));
}

} // end main_package
