namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial interface getter {
    nint m(nint _);
}

partial struct leaf {
    internal nint n;
}

internal static nint m(this ref leaf p, nint x) { return x; }
internal static nint v(this leaf p, nint x) { return x; }

partial struct branch {
    internal leaf leaf;
    internal nint val;
    internal array<nint> arr = new(3);
    internal ж<leaf> ptr;
    internal Func<nint, nint> fn;
}

partial struct tree {
    internal nint n;
    internal leaf leaf;
    internal branch branch;
    internal ж<leaf> ptr;
}

partial struct anyPair {
    internal any g, n;
}

internal static @string run(@string s) {
    fmt.Print(s, " ");
    return s;
}

internal static nint variadic(params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    fmt.Print("used ");
    return len(args);
}

internal static nint fixedAny(any g, any n) {
    fmt.Print("used ");
    return 0;
}

internal static nint typed(Func<nint, nint> g, any n) {
    fmt.Print("used ");
    return 0;
}

internal static nint typedPtr(ref leaf p, any n) {
    fmt.Print("used ");
    return 0;
}

internal static nint asGetter(getter g, any n) {
    fmt.Print("used ");
    return 0;
}

internal static nint generic<T>(T a, any n) {
    fmt.Print("used ");
    return 0;
}

internal static void boxed() {
    getter i = default;
    ж<tree> w = default;
    ж<leaf> p = default;
    ж<array<nint>> pa = ж<array<nint>>.NilBoxOfDims(3L);
    ж<getter> pg = default;
    var s = slice<ж<leaf>>([]);
    var fs = slice<Func<nint, nint>>([]);
    nint k = 5;

    var iʗ1 = i;
    @try("boxed interface method variadic", [GoFunc("boxed.func1")] () => {
        variadic(iʗ1.m, run("a"));
    });
    var iʗ2 = i;
    @try("boxed interface method fixedAny", [GoFunc("boxed.func2")] () => {
        fixedAny(iʗ2.m, run("a"));
    });
    var iʗ3 = i;
    @try("boxed interface method lit", [GoFunc("boxed.func3")] () => {
        _ = slice<any>([iʗ3.m, run("a")]);
    });
    var iʗ4 = i;
    @try("boxed interface method sprint", [GoFunc("boxed.func4")] () => {
        fmt.Sprint(iʗ4.m, run("a"));
    });
    var iʗ5 = i;
    @try("boxed interface method typed", [GoFunc("boxed.func5")] () => {
        var evalᴛ1 = run("a");
        typed(iʗ5.m, evalᴛ1);
    });
    var iʗ6 = i;
    @try("boxed interface method struct lit", [GoFunc("boxed.func6")] () => {
        _ = new anyPair(iʗ6.m, run("a"));
    });
    var iʗ7 = i;
    @try("boxed interface method conv", [GoFunc("boxed.func7")] () => {
        fixedAny((any)iʗ7.m, run("a"));
    });
    var iʗ8 = i;
    @try("boxed interface method second", [GoFunc("boxed.func8")] () => {
        fixedAny(run("a"), iʗ8.m);
    });
    var iʗ9 = i;
    @try("boxed interface method between", [GoFunc("boxed.func9")] () => {
        variadic(run("a"), iʗ9.m, run("b"));
    });
    var iʗ10 = i;
    @try("boxed interface method assign", [GoFunc("boxed.func10")] () => {
        any x = iʗ10.m, y = run("a");
        fmt.Print(x, y);
    });
    var iʗ11 = i;
    @try("boxed interface method assign2", [GoFunc("boxed.func11")] () => {
        any x = default, y = default;
        var iʗ12 = iʗ11;
                (x, y) = (iʗ12.m, run("a"));
        fmt.Print(x, y);
    });
    var iʗ13 = i;
    @try("boxed interface method define", [GoFunc("boxed.func12")] () => {
        var evalᴛ2 = run("a");
        
        var iʗ14 = iʗ13;
        var x = iʗ14.m;
        @string y = evalᴛ2;
        fmt.Print((x).OrTypedNilFunc(), y);
    });
    var iʗ15 = i;
    @try("boxed interface method gen", [GoFunc("boxed.func13")] () => {
        var evalᴛ3 = run("a");
        generic<Func<nint, nint>>(iʗ15.m, evalᴛ3);
    });
    var iʗ16 = i;
    @try("boxed interface method gen any", [GoFunc("boxed.func14")] () => {
        generic<any>(iʗ16.m, run("a"));
    });
    var iʗ17 = i;
    @try("boxed interface method return", [GoFunc("boxed.func15")] () => {
        var iʗ18 = iʗ17;
        (_, _) = func([GoFunc("boxed.func15.1")] (any, any) () => {
            return (iʗ18.m, run("a"));
        })();
    });
    var iʗ19 = i;
    @try("boxed interface method return typed", [GoFunc("boxed.func16")] () => {
        var iʗ20 = iʗ19;
        (_, _) = func([GoFunc("boxed.func16.1")] (Func<nint, nint>, any) () => {
            var evalᴛ4 = run("a");
            return (iʗ20.m, evalᴛ4);
        })();
    });
    var iʗ21 = i;
    @try("boxed interface method map lit", [GoFunc("boxed.func17")] () => {
        _ = new map<@string, any>{[run("k")] = iʗ21.m, [run("a")] = run("b")};
    });
    var iʗ22 = i;
    @try("boxed interface method defer", [GoFunc("boxed.func18")] () => { GoFrame ᒐ = default; try {
        defer((ᴛ1, ᴛ2) => variadic(ᴛ1, ᴛ2), iʗ22.m, run("a"), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var iʗ23 = i;
    @try("boxed interface method nested", [GoFunc("boxed.func19")] () => {
        variadic(variadic(iʗ23.m), run("a"));
    });
    var iʗ24 = i;
    @try("boxed interface method paren", [GoFunc("boxed.func20")] () => {
        variadic((iʗ24.m), run("a"));
    });
    var wʗ1 = w;
    @try("boxed ptr any", [GoFunc("boxed.func21")] () => {
        variadic(wʗ1.Ꮡleaf.m, run("a"));
    });
    var wʗ2 = w;
    @try("boxed ptr typed", [GoFunc("boxed.func22")] () => {
        var evalᴛ5 = run("a");
        typed(wʗ2.Ꮡleaf.m, evalᴛ5);
    });
    var wʗ3 = w;
    @try("boxed ptr inner any", [GoFunc("boxed.func23")] () => {
        variadic(wʗ3.Ꮡbranch.Ꮡleaf.m, run("a"));
    });
    var pʗ1 = p;
    @try("boxed val any", [GoFunc("boxed.func24")] () => {
        var recvʗ1 = ~pʗ1;
        variadic([GoWrapper("leaf.v-fm")] (nint p1) => recvʗ1.v(p1), run("a"));
    });
    var pʗ2 = p;
    @try("boxed val typed", [GoFunc("boxed.func25")] () => {
        var evalᴛ6 = run("a");
        var recvʗ2 = ~pʗ2;
        typed([GoWrapper("leaf.v-fm")] (nint p1) => recvʗ2.v(p1), evalᴛ6);
    });
    var wʗ4 = w;
    @try("boxed val field any", [GoFunc("boxed.func26")] () => {
        var recvʗ3 = wʗ4.leaf;
        variadic([GoWrapper("leaf.v-fm")] (nint p1) => recvʗ3.v(p1), run("a"));
    });
    var wʗ5 = w;
    @try("boxed val field typed", [GoFunc("boxed.func27")] () => {
        var evalᴛ7 = run("a");
        var recvʗ4 = wʗ5.leaf;
        typed([GoWrapper("leaf.v-fm")] (nint p1) => recvʗ4.v(p1), evalᴛ7);
    });
    var pʗ3 = p;
    @try("boxed ptr nil ok any", [GoFunc("boxed.func28")] () => {
        variadic(pʗ3.m, run("a"));
    });
    var sʗ1 = s;
    @try("boxed index any", [GoFunc("boxed.func29")] () => {
        variadic(sʗ1[k].m, run("a"));
    });
    var sʗ2 = s;
    @try("boxed index typed", [GoFunc("boxed.func30")] () => {
        var evalᴛ8 = run("a");
        typed(sʗ2[k].m, evalᴛ8);
    });
    var pgʗ1 = pg;
    @try("boxed pg any", [GoFunc("boxed.func31")] () => {
        variadic((pgʗ1.ValueSlot).m, run("a"));
    });
    var pgʗ2 = pg;
    @try("boxed pg typed", [GoFunc("boxed.func32")] () => {
        var evalᴛ9 = run("a");
        typed((pgʗ2.ValueSlot).m, evalᴛ9);
    });
    var fsʗ1 = fs;
    @try("func index any", [GoFunc("boxed.func33")] () => {
        var evalᴛ10 = run("a");
        variadic((fsʗ1[k]).OrTypedNilFunc(), evalᴛ10);
    });
    var fsʗ2 = fs;
    @try("func index typed", [GoFunc("boxed.func34")] () => {
        var evalᴛ11 = run("a");
        typed(fsʗ2[k], evalᴛ11);
    });
    var wʗ6 = w;
    @try("addr any", [GoFunc("boxed.func35")] () => {
        variadic(wʗ6.Ꮡleaf, run("a"));
    });
    var wʗ7 = w;
    @try("addr typed", [GoFunc("boxed.func36")] () => {
        var evalᴛ12 = run("a");
        typedPtr(ref (wʗ7.Ꮡleaf).DerefOrNull(), evalᴛ12);
    });
    var wʗ8 = w;
    @try("addr face", [GoFunc("boxed.func37")] () => {
        asGetter(new leafжgetter(wʗ8.Ꮡleaf), run("a"));
    });
    var wʗ9 = w;
    @try("addr inner any", [GoFunc("boxed.func38")] () => {
        fixedAny(wʗ9.Ꮡbranch.Ꮡleaf, run("a"));
    });
    var wʗ10 = w;
    @try("addr lit", [GoFunc("boxed.func39")] () => {
        _ = slice<any>([wʗ10.Ꮡleaf, run("a")]);
    });
    var wʗ11 = w;
    @try("addr sprint", [GoFunc("boxed.func40")] () => {
        fmt.Sprint(wʗ11.Ꮡleaf, run("a"));
    });
    var sʗ3 = s;
    @try("addr index any", [GoFunc("boxed.func41")] () => {
        variadic(Ꮡ(sʗ3, k), run("a"));
    });
    var paʗ1 = pa;
    @try("addr pa any", [GoFunc("boxed.func42")] () => {
        variadic(paʗ1.at<nint>(1), run("a"));
    });
    var wʗ12 = w;
    @try("addr typed lit", [GoFunc("boxed.func43")] () => {
        var evalᴛ13 = func([GoFunc("boxed.func43.1")] ж<leaf> () => {
            run("a");
            return default;
        })();
        _ = slice<ж<leaf>>([wʗ12.Ꮡleaf, evalᴛ13]);
    });
    var wʗ13 = w;
    @try("ptr.field any", [GoFunc("boxed.func44")] () => {
        var evalᴛ14 = run("a");
        variadic(wʗ13.ptr.OrTypedNil(), evalᴛ14);
    });
    var wʗ14 = w;
    @try("ptr.field face", [GoFunc("boxed.func45")] () => {
        var evalᴛ15 = run("a");
        asGetter(new leafжgetter(wʗ14.ptr), evalᴛ15);
    });
    var wʗ15 = w;
    @try("in.ptr any", [GoFunc("boxed.func46")] () => {
        var evalᴛ16 = run("a");
        variadic(wʗ15.branch.ptr.OrTypedNil(), evalᴛ16);
    });
    var wʗ16 = w;
    @try("val any", [GoFunc("boxed.func47")] () => {
        var evalᴛ17 = run("a");
        variadic(wʗ16.branch.val, evalᴛ17);
    });
    var wʗ17 = w;
    @try("n any", [GoFunc("boxed.func48")] () => {
        var evalᴛ18 = run("a");
        variadic(wʗ17.n, evalᴛ18);
    });
    var wʗ18 = w;
    @try("arr any", [GoFunc("boxed.func49")] () => {
        var evalᴛ19 = run("a");
        variadic(wʗ18.branch.arr.Clone(), evalᴛ19);
    });
    var wʗ19 = w;
    @try("fn any", [GoFunc("boxed.func50")] () => {
        var evalᴛ20 = run("a");
        variadic((wʗ19.branch.fn).OrTypedNilFunc(), evalᴛ20);
    });
    var pʗ4 = p;
    @try("deref part any", [GoFunc("boxed.func51")] () => {
        var evalᴛ21 = run("a");
        variadic(pʗ4.Value, evalᴛ21);
    });
    var wʗ20 = w;
    @try("two", [GoFunc("boxed.func52")] () => {
        var evalᴛ22 = run("a");
        var evalᴛ23 = run("b");
        var evalᴛ24 = run("c");
        variadic(evalᴛ22, wʗ20.ptr.OrTypedNil(), evalᴛ23, wʗ20.branch.val, evalᴛ24);
    });
    var wʗ21 = w;
    @try("lit ptr", [GoFunc("boxed.func53")] () => {
        var evalᴛ25 = run("a");
        _ = slice<any>([wʗ21.ptr.OrTypedNil(), evalᴛ25]);
    });
    var wʗ22 = w;
    @try("add", [GoFunc("boxed.func54")] () => {
        var evalᴛ26 = run("a");
        variadic(wʗ22.n + 1, evalᴛ26);
    });
}

} // end main_package
