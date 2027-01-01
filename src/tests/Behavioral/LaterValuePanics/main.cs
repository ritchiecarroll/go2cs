namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct node {
    internal nint v;
    internal nint w;
    internal array<nint> a = new(3);
}

internal static nint g;
internal static slice<nint> gs = [1, 2, 3];
internal static map<nint, nint> gm = new map<nint, nint>{};
internal static nint zero;
internal static nint nine = 9;

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, "recovered:", recover());
    }, ref ᒐ);
    f();
    fmt.Println(name, "went on");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ index(slice<nint> x, nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("index.func1")] () => {
        fmt.Println("index", n, recover());
    }, ref ᒐ);
    n = 1;
    (n, nint v) = (2, x[k]);
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static (nint n, @string s) divide(nint k) { nint n = default; @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("divide.func1")] () => {
        fmt.Println("divide", n, s, recover());
    }, ref ᒐ);
    (n, s) = (1, "a");
    (n, s, nint v) = (2, "b", 10 / k);
    (n, s) = (n + v, s);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, s); }

internal static nint /*n*/ modulo(nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("modulo.func1")] () => {
        fmt.Println("modulo", n, recover());
    }, ref ᒐ);
    (n, nint v) = (2, 10 % k);
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static (nint n, float64 f) constant(nint k) { nint n = default; float64 f = default; GoFrame ᒐ = default; try {
    defer([GoFunc("constant.func1")] () => {
        fmt.Println("constant", n, f, recover());
    }, ref ᒐ);
    n = 2;
    nint v = k / 2;
    (f, var w) = (1.5D, (float64)k / f);
    (n, f) = (n + v, f + w);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, f); }

internal static nint /*n*/ assert(any i) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("assert.func1")] () => {
        fmt.Println("assert", n, recover() != nil);
    }, ref ᒐ);
    (n, @string s) = (2, i._<@string>());
    n = n + len(s);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ deref(ref nint p) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("deref.func1")] () => {
        fmt.Println("deref", n, recover());
    }, ref ᒐ);
    (n, nint v) = (2, p);
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ field(ref node p) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("field.func1")] () => {
        fmt.Println("field", n, recover());
    }, ref ᒐ);
    (n, nint v) = (2, p.w);
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ Δslice(slice<nint> x, nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("slice.func1")] () => {
        fmt.Println("slice", n, recover() != nil);
    }, ref ᒐ);
    (n, var v) = (2, x.slice(k));
    n = n + len(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ toArray(slice<nint> x) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("toArray.func1")] () => {
        fmt.Println("toArray", n, recover() != nil);
    }, ref ᒐ);
    (n, var v) = (2, new array<nint>(x, 4));
    n = n + len(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ shift(nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("shift.func1")] () => {
        fmt.Println("shift", n, recover() != nil);
    }, ref ᒐ);
    (n, nint v) = (2, ((nint)1).Lsh((int64)(k)));
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ ushift(nuint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("ushift.func1")] () => {
        fmt.Println("ushift", n, recover() != nil);
    }, ref ᒐ);
    n = 2;
    nint v = ((nint)1).Lsh(k);
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ compare(any a, any b) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("compare.func1")] () => {
        fmt.Println("compare", n, recover() != nil);
    }, ref ᒐ);
    (n, var v) = (2, AreEqual(a, b));
    fmt.Println(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ lookup(map<any, nint> m, any k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("lookup.func1")] () => {
        fmt.Println("lookup", n, recover() != nil);
    }, ref ᒐ);
    (n, nint v) = (2, m[k]);
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ call(slice<nint> x, nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("call.func1")] () => {
        fmt.Println("call", n, recover());
    }, ref ᒐ);
    (n, nint v) = (2, at(x, k));
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint at(slice<nint> x, nint k) { return x[k]; }

internal static nint /*n*/ blank(slice<nint> x, nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("blank.func1")] () => {
        fmt.Println("blank", n, recover());
    }, ref ᒐ);
    (n, _) = (2, x[k]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static (nint n, nint m) middle(slice<nint> x, nint k) { nint n = default; nint m = default; GoFrame ᒐ = default; try {
    defer([GoFunc("middle.func1")] () => {
        fmt.Println("middle", n, m, recover());
    }, ref ᒐ);
    (n, nint v, m) = (2, x[k], 3);
    (n, m) = (n + v, m);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, m); }

internal static nint /*n*/ first(slice<nint> x, nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("first.func1")] () => {
        fmt.Println("first", n, recover());
    }, ref ᒐ);
    nint v = x[k];
    n = 2;
    n = n + v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static @string /*s*/ strs(slice<nint> x, nint k) { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("strs.func1")] () => {
        fmt.Printf("strs %q %v\n"u8, s, recover());
    }, ref ᒐ);
    (s, nint v) = ("new", x[k]);
    var evalᴛ1 = fmt.Sprint(v);
    s = s + evalᴛ1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static (ж<nint> p, error e) ptr(slice<nint> x, nint k) { heap<ж<nint>>(out var Ꮡp); error e = default; GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.ValueSlot;

    defer([GoFunc("ptr.func1")] () => {
        fmt.Println("ptr", Ꮡp.ValueSlot == nil, e, recover());
    }, ref ᒐ);
    (p, nint v) = (Ꮡ(x, 0), x[k]);
    fmt.Println(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡp.ValueSlot, e); }

internal static (error e, any a) iface(slice<nint> x, nint k) { heap<error>(out var Ꮡe); heap<any>(out var Ꮡa); GoFrame ᒐ = default; try {
    ref var e = ref Ꮡe.ValueSlot;
    ref var a = ref Ꮡa.ValueSlot;

    defer([GoFunc("iface.func1")] () => {
        fmt.Println("iface", Ꮡe.ValueSlot, Ꮡa.ValueSlot, recover());
    }, ref ᒐ);
    (e, nint v) = (fmt.Errorf("x"u8), x[k]);
    (a, nint w) = (v, x[k + 7]);
    (e, a) = (e, w);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡe.ValueSlot, Ꮡa.ValueSlot); }

internal static Func<nint> /*f*/ fn(slice<nint> x, nint k) { heap<Func<nint>>(out var Ꮡf); GoFrame ᒐ = default; try {
    ref var f = ref Ꮡf.ValueSlot;

    defer([GoFunc("fn.func1")] () => {
        fmt.Println("fn", Ꮡf.ValueSlot == nil, recover());
    }, ref ᒐ);
    (f, nint v) = ([GoFunc("fn.func2")] nint () => 1, x[k]);
    fmt.Println(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡf.ValueSlot; }

internal static nint /*n*/ loop(slice<nint> x) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("loop.func1")] () => {
        fmt.Println("loop", n, recover());
    }, ref ᒐ);
    for (nint i = 0; ; i++) {
        nint nΔ1 = i;
        nint v = x[i];
        _ = nΔ1;
        _ = v;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint /*n*/ inIf(slice<nint> x, nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("inIf.func1")] () => {
        fmt.Println("inIf", n, recover());
    }, ref ᒐ);
    nint nΔ1 = 2;
    nint v = x[k]; if (v > 0) {
        n = nΔ1; goto ᒐdone;
    }
    n = 0;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return n; }

internal static nint /*n*/ inInit(slice<nint> x, nint k) { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("inInit.func1")] () => {
        fmt.Println("inInit", n, recover());
    }, ref ᒐ);
    for ((n, _) = (2, x[k]); n < 5; (n, _) = (n + 1, x[k + n])) {
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void clauses(nint k) {
    nint n = default;
    for ((n, _) = (2, k); n < 4; n++) {
    }
    fmt.Println(n);
    for ((_, n) = (k, 1); n < 4; (n, _) = (n + 1, k)) {
    }
    fmt.Println(n);
    for ((_, n, _) = (k, 1, k); n < 4; (_, _, n) = (k, k, n + 2)) {
    }
    fmt.Println(n);
    for ((nint i, _) = (0, k); i < 1; i++) {
        fmt.Println(i);
    }
    (n, _) = (7, k); if (n > k) {
        fmt.Println(n);
    }
}

internal static partial void main() {
    clauses(3);
    var x = slice<nint>([1, 2, 3]);
    foreach (var (_, k) in range(slice<nint>([1, 9]))) {
        var xʗ1 = x;
        @try("index", [GoFunc("main.func1")] () => {
            fmt.Println(index(xʗ1, k));
        });
        var xʗ2 = x;
        @try("slice", [GoFunc("main.func2")] () => {
            fmt.Println(Δslice(xʗ2, k));
        });
        var xʗ3 = x;
        @try("call", [GoFunc("main.func3")] () => {
            fmt.Println(call(xʗ3, k));
        });
        var xʗ4 = x;
        @try("blank", [GoFunc("main.func4")] () => {
            fmt.Println(blank(xʗ4, k));
        });
        var xʗ5 = x;
        @try("middle", [GoFunc("main.func5")] () => {
            var (ᴛ1, ᴛ2) = middle(xʗ5, k);
            fmt.Println(ᴛ1, ᴛ2);
        });
        var xʗ6 = x;
        @try("first", [GoFunc("main.func6")] () => {
            fmt.Println(first(xʗ6, k));
        });
        var xʗ7 = x;
        @try("strs", [GoFunc("main.func7")] () => {
            fmt.Println(strs(xʗ7, k));
        });
        var xʗ8 = x;
        @try("ptr", [GoFunc("main.func8")] () => {
            var (pΔ1, e) = ptr(xʗ8, k);
            fmt.Println(pΔ1 == nil, e);
        });
        var xʗ9 = x;
        @try("iface", [GoFunc("main.func9")] () => {
            var (ᴛ3, ᴛ4) = iface(xʗ9, k);
            fmt.Println(ᴛ3, ᴛ4);
        });
        var xʗ10 = x;
        @try("fn", [GoFunc("main.func10")] () => {
            fmt.Println(fn(xʗ10, k) == nil);
        });
        var xʗ11 = x;
        @try("inIf", [GoFunc("main.func11")] () => {
            fmt.Println(inIf(xʗ11, k));
        });
        var xʗ12 = x;
        @try("inInit", [GoFunc("main.func12")] () => {
            fmt.Println(inInit(xʗ12, k));
        });
    }
    foreach (var (_, k) in range(slice<nint>([2, 0]))) {
        @try("divide", [GoFunc("main.func13")] () => {
            var (ᴛ5, ᴛ6) = divide(k);
            fmt.Println(ᴛ5, ᴛ6);
        });
        @try("modulo", [GoFunc("main.func14")] () => {
            fmt.Println(modulo(k));
        });
        @try("constant", [GoFunc("main.func15")] () => {
            var (ᴛ7, ᴛ8) = constant(k);
            fmt.Println(ᴛ7, ᴛ8);
        });
    }
    @try("assert", [GoFunc("main.func16")] () => {
        fmt.Println(assert("abc"));
    });
    @try("assert", [GoFunc("main.func17")] () => {
        fmt.Println(assert((nint)3));
    });
    @try("deref", [GoFunc("main.func18")] () => {
        ref var v = ref heap<nint>(3, out var Ꮡv);
        fmt.Println(deref(ref (Ꮡv).DerefOrNull()));
    });
    @try("deref", [GoFunc("main.func19")] () => {
        fmt.Println(deref(ref ((ж<nint>)default).DerefOrNull()));
    });
    @try("field", [GoFunc("main.func20")] () => {
        var ᴛ9 = new node(w: 4);
        fmt.Println(field(ref ᴛ9));
    });
    @try("field", [GoFunc("main.func21")] () => {
        fmt.Println(field(ref ((ж<node>)default).DerefOrNull()));
    });
    var xʗ13 = x;
    @try("toArray", [GoFunc("main.func22")] () => {
        fmt.Println(toArray(xʗ13));
    });
    @try("shift", [GoFunc("main.func23")] () => {
        fmt.Println(shift(-1));
    });
    @try("shift", [GoFunc("main.func24")] () => {
        fmt.Println(shift(3));
    });
    @try("ushift", [GoFunc("main.func25")] () => {
        fmt.Println(ushift(3));
    });
    @try("compare", [GoFunc("main.func26")] () => {
        fmt.Println(compare((nint)1, (nint)1));
    });
    @try("compare", [GoFunc("main.func27")] () => {
        fmt.Println(compare(slice<nint>([]), slice<nint>([])));
    });
    @try("lookup", [GoFunc("main.func28")] () => {
        fmt.Println(lookup(new map<any, nint>{[(nint)1] = 2}, (nint)1));
    });
    @try("lookup", [GoFunc("main.func29")] () => {
        fmt.Println(lookup(new map<any, nint>{[(nint)1] = 2}, slice<nint>([])));
    });
    var xʗ14 = x;
    @try("loop", [GoFunc("main.func30")] () => {
        fmt.Println(loop(xʗ14));
    });

    ref var c = ref heap<nint>(1, out var Ꮡc);
    var xʗ15 = x;
    @try("captured", [GoFunc("main.func31")] () => {
        nint v = default;
        (Ꮡc.Value, v) = (7, xʗ15[nine]);
        _ = v;
    });
    fmt.Println("captured", c);
    var xʗ16 = x;
    func([GoFunc("main.func32")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func32.1")] () => {
            recover();
        }, ref ᒐ);
        nint cΔ1 = 8;
        nint v = xʗ16[nine];
        _ = cΔ1;
        _ = v;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("shadowed", c);
    @try("captured blank", [GoFunc("main.func33")] () => {
        (Ꮡc.Value, _) = (9, 10 / zero);
    });
    fmt.Println("captured blank", c);
    var xʗ17 = x;
    @try("package", [GoFunc("main.func34")] () => {
        (g, _) = (1, xʗ17[nine]);
    });
    any i = (nint)3;
    var iʗ1 = i;
    @try("package 2", [GoFunc("main.func35")] () => {
        (g, _) = (1, iʗ1._<@string>() != ""u8);
    });
    fmt.Println("package", g);
    var m = new map<nint, nint>{};
    ж<nint> p = default;
    var n = Ꮡ(new node());
    var mʗ1 = m;
    var pʗ1 = p;
    @try("map", [GoFunc("main.func36")] () => {
        (mʗ1[0], _) = (1, pʗ1.Value);
    });
    var xʗ18 = x;
    @try("map 2", [GoFunc("main.func37")] () => {
        (gm[0], _) = (1, xʗ18[nine]);
    });
    var xʗ19 = x;
    @try("element", [GoFunc("main.func38")] () => {
        (xʗ19[0], _) = (100, xʗ19[nine]);
    });
    @try("element 2", [GoFunc("main.func39")] () => {
        (gs[0], _) = (100, 7 / zero);
    });
    var nʗ1 = n;
    var xʗ20 = x;
    @try("field 2", [GoFunc("main.func40")] () => {
        (nʗ1.v, _) = (100, xʗ20[nine]);
    });
    var nʗ2 = n;
    var xʗ21 = x;
    @try("array", [GoFunc("main.func41")] () => {
        (nʗ2.a[1], _) = (100, xʗ21[nine]);
    });
    var nʗ3 = n;
    var pʗ2 = p;
    @try("ptr field", [GoFunc("main.func42")] () => {
        ((nʗ3.Value).w, _) = (100, pʗ2.Value);
    });
    var q = Ꮡc;
    var qʗ1 = q;
    var xʗ22 = x;
    @try("star", [GoFunc("main.func43")] () => {
        (qʗ1.Value, _) = (100, xʗ22[nine]);
    });
    fmt.Println(m, gm, x, gs, n.Value, c);

    var mʗ2 = m;
    var nʗ4 = n;
    var qʗ2 = q;
    var xʗ23 = x;
    [GoFunc("main.func44")] nint see(@string what) {
        fmt.Println(what, mʗ2[0], xʗ23[0], nʗ4.v, nʗ4.a[1], qʗ2.Value);
        return 1;
    }
    (m[0], _) = (5, see("map"));
    (x[0], _) = (5, see("element"));
    (n.v, _) = (5, see("field"));
    (n.a[1], _) = (5, see("array"));
    (q.Value, _) = (5, see("star"));
    (_, m[0]) = (see("after"), 6);
    (x[1], _, x[2]) = (7, see("three"), 8);
    fmt.Println(m, x, n.Value, c);

    var mʗ3 = m;
    var pʗ3 = p;
    @try("two", [GoFunc("main.func45")] () => {
        (mʗ3[0], Ꮡc.Value) = (1, pʗ3.Value);
    });
    var mʗ4 = m;
    var xʗ24 = x;
    @try("two el", [GoFunc("main.func46")] () => {
        (mʗ4[0], xʗ24[1]) = (1, xʗ24[nine]);
    });
    fmt.Println(m, x, c);
    receivers();
    boxed();
    boxedValues();
}

} // end main_package
