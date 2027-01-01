namespace go;

using errors = errors_package;
using fmt = fmt_package;
using strconv = strconv_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct node {
    internal nint n;
    internal ж<node> next;
    internal error err;
}

internal static nint x = 1;
internal static ж<node> p = Ꮡ(new node(n: 1));
internal static map<nint, nint> m = new map<nint, nint>{[1] = 10, [2] = 20, [12] = 120, [111] = 5};
internal static channel<nint> ch = new channel<nint>(10);
internal static any i;
internal static slice<nint> s = [0, 1, 2, 3];

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object changedˢ = (@string)"changed"u8;

internal static partial nint b() {
    x += 10;
    p.n += 10;
    i = changedˢ;
    return 100;
}

internal static void reset() {
    (x, i) = (1, (nint)7);
    p = Ꮡ(new node(n: 1));
    s = [0, 1, 2, 3];
}

internal static nint say(@string t) {
    fmt.Print(t, " ");
    return len(t);
}

internal static (nint, nint) two(nint a, nint b) { return (a, b); }
internal static (any, any, error) three(nint a, any c, any d) { return (fmt.Sprint(a, c), d, errors.New("e")); }
internal static (nint, nint) pair(this ref node n, nint a, nint b) { return (n.n + a, b); }
internal static (nint, nint) vpair(this node n, nint a, nint b) { return (n.n + a, b); }
internal static nint sum(nint a, nint b) { return a + b; }

internal static ж<node> mk(@string t) {
    say(t);
    return p;
}

internal static (nint a, nint c) named() { nint a = default; nint c = default; GoFrame ᒐ = default; try {
    defer([GoFunc("named.func1")] () => {
        a++;
    }, ref ᒐ);
    var evalᴛ1 = b();
    (a, c) = two(x, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (a, c); }

internal static (nint, nint) ret() {
    var evalᴛ1 = b();
    return two(x, evalᴛ1);
}

internal static (nint, nint) retm() {
    var evalᴛ1 = b();
    return p.pair(x, evalᴛ1);
}

internal static (nint a, error e) assign() {
    nint a = default;
    error e = default;

    var evalᴛ1 = b();
    (a, e) = strconv.Atoi(fmt.Sprint(x, evalᴛ1)[..1]);
    return (a, e);
}

internal static partial void @do(@string name, Action f) {
    reset();
    fmt.Print(name, ": ");
    f();
}

internal static void main() {
    @do("method", [GoFunc("main.func1")] () => {
        var evalᴛ1 = b();
        var (v, w) = p.pair(x, evalᴛ1);
        fmt.Println(v, w);
    });
    @do("value method", [GoFunc("main.func2")] () => {
        var evalᴛ2 = b();
        var (v, w) = p.vpair(x, evalᴛ2);
        fmt.Println(v, w);
    });
    @do("chain", [GoFunc("main.func3")] () => {
        var evalᴛ3 = mk("a");
        var evalᴛ4 = b();
        var evalᴛ5 = say("bb");
        var (v, w) = evalᴛ3.pair(x, evalᴛ4 + evalᴛ5);
        fmt.Println(v, w);
    });
    @do("three", [GoFunc("main.func4")] () => {
        var evalᴛ6 = x == 1;
        var evalᴛ7 = b();
        var (v, w, e) = three(x, evalᴛ6, evalᴛ7);
        fmt.Println(v, w, e);
    });
    @do("blank", [GoFunc("main.func5")] () => {
        var evalᴛ8 = b();
        var (_, w) = two(x, evalᴛ8);
        var evalᴛ9 = b();
        var (v, _) = two(x, evalᴛ9);
        fmt.Println(v, w);
    });
    @do("spread root", [GoFunc("main.func6")] () => {
        var evalᴛ10 = b();
        var (ᴛ1, ᴛ2) = two(x, evalᴛ10);
        var (v, w) = two(ᴛ1, ᴛ2);
        fmt.Println(v, w);
    });
    @do("spread arg", [GoFunc("main.func7")] () => {
        var evalᴛ11 = b();
        var (ᴛ3, ᴛ4) = two(x, evalᴛ11);
        var evalᴛ12 = sum(ᴛ3, ᴛ4);
        var (v, w) = two(x, evalᴛ12);
        fmt.Println(v, w);
    });
    @do("spread after a call", [GoFunc("main.func8")] () => {
        var evalᴛ13 = say("a");
        var (ᴛ5, ᴛ6) = two(say("bb"), x);
        var (v, w) = two(evalᴛ13, sum(ᴛ5, ᴛ6));
        fmt.Println(v, w);
    });
    @do("return", [GoFunc("main.func9")] () => {
        var (ᴛ7, ᴛ8) = ret();
        fmt.Println(ᴛ7, ᴛ8);
    });
    @do("return method", [GoFunc("main.func10")] () => {
        var (ᴛ9, ᴛ10) = retm();
        fmt.Println(ᴛ9, ᴛ10);
    });
    @do("named", [GoFunc("main.func11")] () => {
        var (ᴛ11, ᴛ12) = named();
        fmt.Println(ᴛ11, ᴛ12);
    });
    @do("atoi", [GoFunc("main.func12")] () => {
        var (ᴛ13, ᴛ14) = assign();
        fmt.Println(ᴛ13, ᴛ14);
    });
    @do("if", [GoFunc("main.func13")] () => {
        var evalᴛ14 = b();
        var (v, w) = two(x, evalᴛ14); if (v > 5) {
            fmt.Println(v, w);
        } else {
            var evalᴛ15 = b();
            var (vΔ1, wΔ1) = two(x, evalᴛ15); if (vΔ1 > 0) {
                fmt.Println("else", vΔ1, wΔ1);
            }
        }
    });
    @do("else if", [GoFunc("main.func14")] () => {
        var (v, w) = two(1, x); if (v > 5) {
            fmt.Println(v, w);
        } else {
            var evalᴛ16 = b();
            var (vΔ1, wΔ1) = two(x, evalᴛ16); if (vΔ1 > 0) {
                fmt.Println("else", vΔ1, wΔ1);
            }
        }
    });
    @do("switch init", [GoFunc("main.func15")] () => {
        var evalᴛ17 = b();
        var (v, w) = two(x, evalᴛ17);
        switch (v) {
        case 11: {
            fmt.Println("11", w);
            break;
        }
        default: {
            fmt.Println("default", v, w);
            break;
        }}

    });
    @do("for init", [GoFunc("main.func16")] () => {
        var evalᴛ18 = b();
        for (var (v, w) = two(x, evalᴛ18); v < 13; v++) {
            fmt.Print(v, w, " ");
        }
        fmt.Println();
    });
    @do("for post", [GoFunc("main.func17")] () => {
        nint n = 0;
        for ((nint v, nint w) = (0, 0); n < 3; ) {
            fmt.Print(v, w, " ");
            n++;
            var evalᴛ19 = b();
            (v, w) = two(x, evalᴛ19);
        }
        fmt.Println();
    });
    @do("ok map", [GoFunc("main.func18")] () => {
        var evalᴛ20 = b();
        var evalᴛ21 = sum(evalᴛ20, 0);
        var (v, ok) = m[x + evalᴛ21, ꟷ];
        fmt.Println(v, ok);
    });
    @do("ok map plain", [GoFunc("main.func19")] () => {
        var (v, ok) = m[x, ꟷ];
        fmt.Println(v, ok);
    });
    @do("ok map if", [GoFunc("main.func20")] () => {
        var evalᴛ22 = b();
        var (v, ok) = m[x + evalᴛ22, ꟷ]; if (ok) {
            fmt.Println(v, ok);
        }
    });
    @do("ok map cond", [GoFunc("main.func21")] () => {
        var (v, ok) = m[x, ꟷ]; if (ok && ((b()) is var evalᴛ23 && v + x + evalᴛ23 > 0)) {
            fmt.Println(v, ok, x);
        }
    });
    @do("ok map assign", [GoFunc("main.func22")] () => {
        bool ok = default;
        var evalᴛ24 = b();
        (s[1], ok) = m[x + evalᴛ24, ꟷ];
        fmt.Println(s, ok);
    });
    @do("ok recv", [GoFunc("main.func23")] () => {
        ch.ᐸꟷ(4);
        var evalᴛ25 = b();
        var (v, ok) = ᐸꟷ(pick(x, evalᴛ25), ꟷ);
        fmt.Println(v, ok);
    });
    @do("ok assert", [GoFunc("main.func24")] () => {
        var (v, ok) = i._<nint>(ᐧ);
        fmt.Println(v, ok);
    });
    @do("ok assert call", [GoFunc("main.func25")] () => {
        var evalᴛ26 = b();
        var (v, ok) = idx(x, evalᴛ26)._<nint>(ᐧ);
        fmt.Println(v, ok);
    });
    @do("stores", [GoFunc("main.func26")] () => {
        var evalᴛ27 = say("a");
        var evalᴛ28 = say("bb");
        var evalᴛ29 = b();

        var (ᴛ15, ᴛ16) = two(x, evalᴛ29);
        (s[evalᴛ27], s[evalᴛ28]) = (ᴛ15, ᴛ16);
        fmt.Println(s);
    });
    @do("store reads", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func27")] () => {
        var q = slice<nint>([0, 0, 0, 0]);
        nint k = 0;
        [GoFunc("main.func27.1")] nint f() {
            k++;
            return k;
        }
        var evalᴛ30 = f();

        var (ᴛ17, ᴛ18) = two(k, evalᴛ30);
        (q[k], q[k + 1]) = (ᴛ17, ᴛ18);
        fmt.Println(q, k);
    });
    @do("nil", [GoFunc("main.func28")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func28.1")] () => {
            fmt.Println(recover() != nil, x);
        }, ref ᒐ);
        ж<node> e = default;
        var evalᴛ31 = b();
        var (v, w) = two(e.n, evalᴛ31);
        fmt.Println(v, w);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @do("closure", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func29")] () => {
        nint k = 1;
        [GoFunc("main.func29.1")] nint f() {
            k = 5;
            return k;
        }
        var evalᴛ32 = f();
        var (v, w) = two(k, evalᴛ32);
        var fʗ1 = f;
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func29.2")] (nint, nint) g() {
            var evalᴛ33 = fʗ1();
            return two(k, evalᴛ33);
        }
        fmt.Println(v, w);
        var (ᴛ19, ᴛ20) = g();
        fmt.Println(ᴛ19, ᴛ20);
    });
    @do("var", [GoFunc("main.func30")] () => {
        var evalᴛ34 = b();

        var (v, w) = two(x, evalᴛ34);
        var evalᴛ35 = b();
        var evalᴛ36 = b();

        var (y, ok) = m[x + evalᴛ35 - evalᴛ36, ꟷ];
        fmt.Println(v, w, y, ok);
    });
    @do("func literal argument", [GoFunc("main.func31")] () => {
        var evalᴛ37 = b();
        var (v, w) = func([GoFunc("main.func31.1")] (nint, nint) (nint a, nint c) => {
            return (a, c);
        })(x, evalᴛ37);
        fmt.Println(v, w);
    });
    @do("generic", [GoFunc("main.func32")] () => {
        var evalᴛ38 = b();
        var (v, w) = gen(x, evalᴛ38);
        var evalᴛ39 = b();
        var (y, z) = gen<nint, any>(x, evalᴛ39);
        fmt.Println(v, w, y, z);
    });
    @do("label loop", [GoFunc("main.func33")] () => {
outer:
        foreach (var k in range(3)) {
            var evalᴛ40 = b();
            var (v, w) = two(k + x, evalᴛ40);
            if (v > 20) {
                goto break_outer;
            }
            fmt.Print(v, w, " ");
continue_outer:;
        }
break_outer:;
        fmt.Println();
    });
    @do("select", [GoFunc("main.func34")] () => {
        ch.ᐸꟷ(1);
        var evalᴛ41 = b();
        var selᴛ1 = pick(x, evalᴛ41);
        switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out var v, out var ok): {
            fmt.Println(v, ok);
            break;
        }}
    });
}

internal static (A, B) gen<A, B>(A a, B c) {
    a = a.ΔCopy();
    c = c.ΔCopy();

    return (a, c);
}

internal static channel<nint> pick(nint a, nint c) {
    fmt.Print(a, c, " ");
    return ch;
}

internal static any idx(nint a, nint c) { return a + c; }

} // end main_package
