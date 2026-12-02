namespace go;

using fmt = fmt_package;
using strings = strings_package;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static void sum(channel<nint> c, @string label, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    nint t = 0;
    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    c.ᐸꟷ(t);
    c.ᐸꟷ(len(xs));
    _ = label;
}

internal static void show(@string prefix, params ꓸꓸꓸstring ssʗp) {
    var ss = ssʗp.slice();

    fmt.Println(prefix, len(ss), strings.Join(ss, ","));
}

internal static void gshow<T>(@string prefix, params variadic<T> xsʗp) {
    var xs = xsʗp.slice();

    fmt.Println(prefix, len(xs), xs);
}

partial struct acc {
    internal @string name;
}

internal static void add(this acc a, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    nint t = 0;
    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    fmt.Println("value method", a.name, t);
}

internal static void addp(this ref acc a, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    fmt.Println("pointer method", a.name, len(xs));
}

internal static partial void goroutines() {
    var c = new channel<nint>(0);
    var xs = slice<nint>([10, 20, 30]);
    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3.ꓸꓸꓸ), c, (@string)"a", xs);
    fmt.Println("go spread:", ᐸꟷ(c), ᐸꟷ(c));

    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3.ꓸꓸꓸ), c, (@string)"b", slice<nint>(default));
    fmt.Println("go nil spread:", ᐸꟷ(c), ᐸꟷ(c));

    slice<nint> empty = default;
    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3.ꓸꓸꓸ), c, (@string)"c", empty);
    fmt.Println("go empty spread:", ᐸꟷ(c), ᐸꟷ(c));

    var ys = slice<nint>([1, 2]);
    var start = new channel<EmptyStruct>(0);
    var done = new channel<EmptyStruct>(0);
    var doneʗ1 = done;
    var startʗ1 = start;
    goǃ(ᴛ1 => ((Actionꓸꓸꓸ<nint>)([GoFunc("goroutines.func1")] (params ꓸꓸꓸnint xsΔ1ʗp) => {
        var xsΔ1 = xsΔ1ʗp.slice();
        ᐸꟷ(startʗ1);
        fmt.Println("go literal spread:", len(xsΔ1), xsΔ1);
        close(doneʗ1);
    }))(ᴛ1.ꓸꓸꓸ), ys);
    ys = append(ys, (nint)3);
    close(start);
    ᐸꟷ(done);
    _ = ys;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object deferˢ = (@string)"defer"u8;
private static readonly object fmtˢ = (@string)"fmt"u8;

internal static void deferred() {
    GoFrame ᒐ = default;
    try {
        var ss = slice<@string>(["a", "b"]);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer spread:", ss, ref ᒐ);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer nil spread:", slice<@string>(default), ref ᒐ);

        var tt = slice<@string>(["x", "y"]);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer element write shows:", tt, ref ᒐ);
        tt[0] = "X";
        tt = append(tt, (@string)"z");

        var ints = slice<nint>([4, 5]);
        defer((ᴛ1, ᴛ2) => gshow(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer generic spread:", ints, ref ᒐ);

        ref var a = ref heap<acc>(new acc(name: "first"), out var Ꮡa);
        var aʗ1 = a;
        defer(ᴛ1 => aʗ1.add(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);
        a.name = "second";

        var p = Ꮡ(new acc(name: "ptr"));
        var pʗ1 = p;
        defer(ᴛ1 => pʗ1.addp(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);

        Actionꓸꓸꓸ<@string, @string> f = show;
        var fʗ1 = f;
        defer((ᴛ1, ᴛ2) => fʗ1(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer func value spread:", ss, ref ᒐ);

        var args = slice<any>([deferˢ, fmtˢ, (nint)1]);
        defer(ᴛ1 => fmt.Println(ᴛ1.ꓸꓸꓸ), args, ref ᒐ);

        defer(ᴛ1 => ((Actionꓸꓸꓸ<nint>)([GoFunc("deferred.func1")] (params ꓸꓸꓸnint xsʗp) => {
            var xs = xsʗp.slice();
            fmt.Println("defer literal spread:", xs);
        }))(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);

        fmt.Println("deferred body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void report(this acc a, channel<@string> c, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    c.ᐸꟷ(fmt.Sprint(a.name, " ", len(xs)));
}

partial struct holder {
    internal slice<acc> @as;
    internal map<@string, acc> m;
    internal slice<ж<acc>> ps;
}

internal static acc mk(@string label) {
    fmt.Println("receiver call evaluated:", label);
    return new acc(name: label);
}

internal static Actionꓸꓸꓸ<@string, @string> getf(@string label) {
    fmt.Println("callee call evaluated:", label);
    return show;
}

internal static Actionꓸꓸꓸ<channel<@string>, @string> getw(@string label) {
    fmt.Println("callee call evaluated:", label);
    return [GoFunc("getw.func1")] (channel<@string> c, params ꓸꓸꓸstring ssʗp) => {
        var ss = ssʗp.sslice();
        c.ᐸꟷ(fmt.Sprint("go callee call: ", len(ss)));
    };
}

internal static void deferredOperands() {
    GoFrame ᒐ = default;
    try {
        var xs = slice<nint>([1, 2]);
        var ss = slice<@string>(["p", "q"]);
        ref var h = ref heap<holder>(new holder(@as: [new("as1")], m: new map<@string, acc>{["k"] = new("m1")}, ps: [Ꮡ(new acc(name: "ps1"))]), out var Ꮡh);
        var hʗ1 = h;
        defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), hʗ1.@as[0], xs, ref ᒐ);
        h.@as[0] = new acc("as2");
        var hʗ2 = h;
        defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), hʗ2.m["k"], xs, ref ᒐ);
        h.m["k"] = new acc("m2");
        var hʗ3 = h;
        defer((ᴛ0, ᴛ1) => ᴛ0.addp(ᴛ1.ꓸꓸꓸ), hʗ3.ps[0], xs, ref ᒐ);
        h.ps[0] = Ꮡ(new acc(name: "ps2"));
        defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), mk("defer"), xs, ref ᒐ);
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), getf("defer spread"), (@string)"defer callee call spread:", ss, ref ᒐ);
        defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0(ᴛ1, ᴛ2, ᴛ3, ᴛ4), getf("defer"), (@string)"defer callee call:", (@string)"a", (@string)"b", (@string)"c", ref ᒐ);
        fmt.Println("deferred operands body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goOperands() {
    var xs = slice<nint>([1, 2, 3]);
    var ss = slice<@string>(["p", "q"]);
    var c = new channel<@string>(0);
    var @as = slice<acc>([new("as1")]);
    var asʗ1 = @as;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), asʗ1[0], c, xs);
    @as[0] = new acc("as2");
    fmt.Println("go element receiver:", ᐸꟷ(c));

    var m = new map<@string, acc>{["k"] = new("m1")};
    var mʗ1 = m;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), mʗ1["k"], c, xs);
    m["k"] = new acc("m2");
    fmt.Println("go map receiver:", ᐸꟷ(c));

    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), mk("go"), c, xs);
    fmt.Println("after go call receiver");
    fmt.Println("go call receiver:", ᐸꟷ(c));

    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), getw("go spread"), c, ss);
    fmt.Println("after go callee call");
    fmt.Println(ᐸꟷ(c));
}

partial struct fns {
    internal Actionꓸꓸꓸ<@string, @string> f;
    internal Actionꓸꓸꓸ<channel<@string>, @string> w;
}

internal static Actionꓸꓸꓸ<@string, @string> shown(@string prefix) {
    return [GoFunc("shown.func1")] (@string _, params ꓸꓸꓸstring ssʗp) => {
        var ss = ssʗp.slice();
        var evalᴛ1 = len(ss);
        var evalᴛ2 = strings.Join(ss, ",");
        fmt.Println(prefix, evalᴛ1, evalᴛ2);
    };
}

internal static Actionꓸꓸꓸ<@string, @string> pkgf = shown("package var before");

internal static ж<fns> geth(@string label) {
    fmt.Println("callee holder evaluated:", label);
    return Ꮡ(new fns(f: shown("holder call")));
}

internal static Actionꓸꓸꓸ<@string> getv(@string label) {
    fmt.Println("callee call evaluated:", label);
    return [GoFunc("getv.func1")] (params ꓸꓸꓸstring ssʗp) => {
        var ss = ssʗp.sslice();
        fmt.Println("zero-argument callee call:", label, len(ss));
    };
}

internal static void deferredCallees() {
    GoFrame ᒐ = default;
    try {
        var ss = slice<@string>(["p", "q"]);
        var h = Ꮡ(new fns(f: shown("field before")));
        var hʗ1 = h;
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), hʗ1.f, (@string)"x", ss, ref ᒐ);
        h.f = shown("field after");
        var hʗ2 = h;
        defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0(ᴛ1, ᴛ2, ᴛ3, ᴛ4), hʗ2.f, (@string)"x", (@string)"a", (@string)"b", (@string)"c", ref ᒐ);
        h.f = shown("field last");
        var fs = slice<Actionꓸꓸꓸ<@string, @string>>([shown("element before")]);
        var fsʗ1 = fs;
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), fsʗ1[0], (@string)"x", ss, ref ᒐ);
        fs[0] = shown("element after");
        var fm = new map<@string, Actionꓸꓸꓸ<@string, @string>>{["k"] = shown("map before")};
        var fmʗ1 = fm;
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), fmʗ1["k"], (@string)"x", ss, ref ᒐ);
        fm["k"] = shown("map after");
        ref var f = ref heap<Actionꓸꓸꓸ<@string, @string>>(shown("deref before"), out var Ꮡf);
        var pf = Ꮡf;
        var pfʗ1 = pf;
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), pfʗ1.ValueSlot, (@string)"x", ss, ref ᒐ);
        pf.ValueSlot = shown("deref after");
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), pkgf, (@string)"x", ss, ref ᒐ);
        pkgf = shown("package var after");
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), geth("defer").f, (@string)"x", ss, ref ᒐ);
        defer(ᴛ0 => ᴛ0(), getv("defer"), ref ᒐ);
        fmt.Println("deferred callees body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goCallees() {
    var c = new channel<@string>(0);
    var ss = slice<@string>(["p", "q"]);
    var h = Ꮡ(new fns(w: [GoFunc("goCallees.func1")] (channel<@string> cΔ1, params ꓸꓸꓸstring ssΔ1ʗp) => {
        var ssΔ1 = ssΔ1ʗp.sslice();
        cΔ1.ᐸꟷ(fmt.Sprint("go field before ", len(ssΔ1)));
    }));
    var hʗ1 = h;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), hʗ1.w, c, ss);
    h.w = [GoFunc("goCallees.func2")] (channel<@string> cΔ2, params ꓸꓸꓸstring ssΔ2ʗp) => {
        var ssΔ2 = ssΔ2ʗp.sslice();
        cΔ2.ᐸꟷ("go field after");
    };
    fmt.Println(ᐸꟷ(c));

    var ws = new Actionꓸꓸꓸ<channel<@string>, @string>[]{[GoFunc("goCallees.func3")] (channel<@string> cΔ3, params ꓸꓸꓸstring ssΔ3ʗp) => {
        var ssΔ3 = ssΔ3ʗp.sslice();
        cΔ3.ᐸꟷ("go element before");
    }}.slice();
    var wsʗ1 = ws;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), wsʗ1[0], c, ss);
    ws[0] = [GoFunc("goCallees.func4")] (channel<@string> cΔ4, params ꓸꓸꓸstring ssΔ4ʗp) => {
        var ssΔ4 = ssΔ4ʗp.sslice();
        cΔ4.ᐸꟷ("go element after");
    };
    fmt.Println(ᐸꟷ(c));

    var done = new channel<bool>(0);
    var start = new channel<bool>(0);
    var doneʗ1 = done;
    var startʗ1 = start;
    goǃ(ᴛ0 => ᴛ0(), func([GoFunc("goCallees.func5")] Actionꓸꓸꓸ<@string> (@string label) => {
        fmt.Println("callee call evaluated:", label);
        var doneʗ2 = doneʗ1;
        var startʗ2 = startʗ1;
        return [GoFunc("goCallees.func5.1")] (params ꓸꓸꓸstring ssΔ5ʗp) => {
            var ssΔ5 = ssΔ5ʗp.sslice();
            ᐸꟷ(startʗ2);
            fmt.Println("go zero-argument callee call:", len(ssΔ5));
            doneʗ2.ᐸꟷ(true);
        };
    })("go"));
    fmt.Println("after go zero-argument callee call");
    close(start);
    ᐸꟷ(done);
}

internal delegate void cancel();

internal static Actionꓸꓸꓸ<@string, @string> /*g*/ paramCallee(Actionꓸꓸꓸ<@string, @string> f, cancel c, Func<nint> r, Actionꓸꓸꓸ<@string> v) {
    Actionꓸꓸꓸ<@string, @string> g = default;
    GoFrame ᒐ = default;
    try {
        g = shown("result before");
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), g, (@string)"x", (@string)"1", ref ᒐ);
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), f, (@string)"x", (@string)"1", ref ᒐ);
        defer(ᴛ0 => ᴛ0(), c, ref ᒐ);
        defer(ᴛ0 => ᴛ0(), r, ref ᒐ);
        defer(ᴛ0 => ᴛ0(), v, ref ᒐ);
        f = shown("param after");
        c = [GoFunc("paramCallee.func1")] () => {
            fmt.Println("named zero-argument param after");
        };
        r = [GoFunc("paramCallee.func2")] nint () => {
            fmt.Println("result zero-argument param after");
            return 0;
        };
        v = [GoFunc("paramCallee.func3")] (params ꓸꓸꓸstring _ʗp) => {
            fmt.Println("variadic zero-argument param after");
        };
        g = shown("result after");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return g;
}

internal static void deferredLocalCallees() {
    GoFrame ᒐ = default;
    try {
        var ss = slice<@string>(["p", "q"]);
        paramCallee(shown("param before"),
            [GoFunc("deferredLocalCallees.func1")] () => {
                fmt.Println("named zero-argument param before");
            },
            [GoFunc("deferredLocalCallees.func2")] () => {
                fmt.Println("result zero-argument param before");
                return 0;
            },
            [GoFunc("deferredLocalCallees.func3")] (params ꓸꓸꓸstring _ʗp) => {
                fmt.Println("variadic zero-argument param before");
            });

        ref var f = ref heap<Actionꓸꓸꓸ<@string, @string>>(shown("literal reads before"), out var Ꮡf);
        [GoFunc("deferredLocalCallees.func4")] void show() {
            Ꮡf.ValueSlot("r");
        }
        show();
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), Ꮡf.ValueSlot, (@string)"x", (@string)"1", ref ᒐ);
        f = shown("literal reads after");

        ref var o = ref heap<Actionꓸꓸꓸ<@string, @string>>(shown("outer before"), out var Ꮡo);
        var ssʗ1 = ss;
        func([GoFunc("deferredLocalCallees.func5")] () => {
            GoFrame ᒐ = default;
            try {
                defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), Ꮡo.ValueSlot, (@string)"x", ssʗ1, ref ᒐ);
                Ꮡo.ValueSlot = shown("outer after");
            }
            catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
            finally { ᒐ.Run(); }
        })();

        ref var w = ref heap<Actionꓸꓸꓸ<@string, @string>>(shown("literal writes before"), out var Ꮡw);
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), Ꮡw.ValueSlot, (@string)"x", (@string)"1", ref ᒐ);
        func([GoFunc("deferredLocalCallees.func6")] () => {
            Ꮡw.ValueSlot = shown("literal writes after");
        })();
        fmt.Println("deferred local callees body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goLocalCallees() {
    var c = new channel<@string>(0);
    var ss = slice<@string>(["p", "q"]);
    ref var w = ref heap<Actionꓸꓸꓸ<channel<@string>, @string>>([GoFunc("goLocalCallees.func1")] (channel<@string> cΔ1, params ꓸꓸꓸstring ssΔ1ʗp) => {
        var ssΔ1 = ssΔ1ʗp.sslice();
        cΔ1.ᐸꟷ(fmt.Sprint("go literal-read local before ", len(ssΔ1)));
    }, out var Ꮡw);
    [GoFunc("goLocalCallees.func2")] void peek() {
        _ = Ꮡw.ValueSlot;
    }
    peek();
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), Ꮡw.ValueSlot, c, ss);
    w = [GoFunc("goLocalCallees.func3")] (channel<@string> cΔ2, params ꓸꓸꓸstring ssΔ2ʗp) => {
        var ssΔ2 = ssΔ2ʗp.sslice();
        cΔ2.ᐸꟷ("go literal-read local after");
    };
    fmt.Println(ᐸꟷ(c));
}

internal delegate void stopper(error _Δp0);

internal static channel<@string> stopc = new channel<@string>(0);

internal static void useStop(nint n, stopper s) {
    if (s != nil) {
        s(default);
    }
    fmt.Println("named", n, s == nil);
}

internal static void sendStop(nint n, stopper s) {
    var evalᴛ1 = s == nil;
    var evalᴛ2 = fmt.Sprint("go named ", n, " ", evalᴛ1);
    stopc.ᐸꟷ(evalᴛ2);
}

internal static (nint, Action<error>) twoStop() {
    return (4, [GoFunc("twoStop.func1")] (error _) => {
        fmt.Println("stop called");
    });
}

internal static (nint, Action<error>) twoStopNil() { return (5, default); }

partial struct user {
    internal @string tag;
}

internal static void use(this user u, nint n, stopper s) { fmt.Println(u.tag, n, s == nil); }

internal static partial void spreadConversions() {
    GoFrame ᒐ = default;
    try {
        defer(ᴛ1 => useStop(ᴛ1.Item1, builtin.NilSafeDelegateConversion<stopper, Action<error>>(ᴛ1.Item2)), twoStop(), ref ᒐ);
        ref var u = ref heap<user>(new user("method"), out var Ꮡu);
        var uʗ1 = u;
        defer(ᴛ1 => uʗ1.use(ᴛ1.Item1, builtin.NilSafeDelegateConversion<stopper, Action<error>>(ᴛ1.Item2)), twoStopNil(), ref ᒐ);
        goǃ(ᴛ1 => sendStop(ᴛ1.Item1, builtin.NilSafeDelegateConversion<stopper, Action<error>>(ᴛ1.Item2)), twoStop());
        fmt.Println(ᐸꟷ(stopc));
        goǃ(ᴛ1 => sendStop(ᴛ1.Item1, builtin.NilSafeDelegateConversion<stopper, Action<error>>(ᴛ1.Item2)), twoStopNil());
        fmt.Println(ᐸꟷ(stopc));
        fmt.Println("spread conversions body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal delegate void wide(nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16);

partial struct conn {
    internal nint n;
}

internal static void shut16(this ref conn c, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    fmt.Println("receiver sixteen", c.n, a1 + a16);
}

internal static void shut3(this ref conn c, nint a1, nint a2, nint a3) { fmt.Println("receiver three", c.n, a1 + a3); }

internal static void wide1(nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    fmt.Println("wide before", a1 + a16);
}

internal static void wide2(nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    fmt.Println("wide after", a1 + a16);
}

internal static partial void boxedCallees() {
    GoFrame ᒐ = default;
    try {
        ref var w = ref heap<wide>(new wide(wide1), out var Ꮡw);
        defer(builtin.NilSafeDelegateConversion<Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>, wide>(Ꮡw.ValueSlot), (nint)1, (nint)2, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, (nint)9, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (nint)16, ref ᒐ);
        func([GoFunc("boxedCallees.func1")] () => {
            Ꮡw.ValueSlot = wide2;
        })();

        ref var p = ref heap<Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>>(wide1, out var Ꮡp);
        defer(Ꮡp.ValueSlot, (nint)1, (nint)2, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, (nint)9, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (nint)16, ref ᒐ);
        func([GoFunc("boxedCallees.func2")] () => {
            Ꮡp.ValueSlot = wide2;
        })();

        ref var v = ref heap<slice<conn>>(slice<conn>([new(7)]), out var Ꮡv);
        defer(Ꮡ(Ꮡv.ValueSlot, 0).shut16, (nint)1, (nint)2, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, (nint)9, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (nint)16, ref ᒐ);
        defer(Ꮡ(Ꮡv.ValueSlot, 0).shut3, (nint)1, (nint)2, (nint)3, ref ᒐ);
        func([GoFunc("boxedCallees.func3")] () => {
            Ꮡv.ValueSlot = [new(9)];
        })();

        var done = new channel<bool>(0);
        var doneʗ1 = done;
        ref var g = ref heap<Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>>([GoFunc("boxedCallees.func4")] (nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => {
            fmt.Println("go wide before", a1 + a16);
            doneʗ1.ᐸꟷ(true);
        }, out var Ꮡg);
        goǃ(Ꮡg.ValueSlot, (nint)1, (nint)2, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, (nint)9, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (nint)16);
        ᐸꟷ(done);
        func([GoFunc("boxedCallees.func5")] () => {
            Ꮡg.ValueSlot = default;
        })();
        fmt.Println("boxed callees body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void shut0(this ref conn c) { fmt.Println("late shut0", c.n); }
internal static void val0(this conn c) { fmt.Println("late val0", c.n); }
internal static void val3(this conn c, nint a, nint b, nint d) { fmt.Println("late val3", c.n, a + b + d); }
internal static void shutGo(this ref conn c, channel<bool> done) {
    fmt.Println("late go", c.n);
    done.ᐸꟷ(true);
}

partial struct hold {
    internal conn c;
    internal ж<conn> p;
}

internal static partial void lateReceivers() {
    GoFrame ᒐ = default;
    try {
        ref var p = ref heap<ж<conn>>(Ꮡ(new conn(8)), out var Ꮡp);
        var pʗ1 = p;
        defer(pʗ1.shut0, ref ᒐ);
        var pʗ2 = p;
        defer(ᴛ0 => ᴛ0.val0(), (~pʗ2), ref ᒐ);
        func([GoFunc("lateReceivers.func1")] () => {
            Ꮡp.ValueSlot = Ꮡ(new conn(80));
        })();

        ref var v = ref heap<slice<conn>>(slice<conn>([new(6)]), out var Ꮡv);
        var vʗ1 = v;
        defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.val3(ᴛ1, ᴛ2, ᴛ3), vʗ1[0], 1, 2, 3, ref ᒐ);
        func([GoFunc("lateReceivers.func2")] () => {
            Ꮡv.ValueSlot = [new(60)];
        })();

        ref var h = ref heap<hold>(new hold(c: new conn(5), p: Ꮡ(new conn(4))), out var Ꮡh);
        var hʗ1 = h;
        defer(ᴛ0 => ᴛ0.val0(), hʗ1.c, ref ᒐ);
        var hʗ2 = h;
        defer(hʗ2.p.shut0, ref ᒐ);
        func([GoFunc("lateReceivers.func3")] () => {
            Ꮡh.Value = new hold(c: new conn(50), p: Ꮡ(new conn(40)));
        })();

        ref var m = ref heap<map<@string, ж<conn>>>(new map<@string, ж<conn>>{["a"] = Ꮡ(new conn(3))}, out var Ꮡm);
        var mʗ1 = m;
        defer(mʗ1["a"].shut0, ref ᒐ);
        func([GoFunc("lateReceivers.func4")] () => {
            Ꮡm.ValueSlot = new map<@string, ж<conn>>{["a"] = Ꮡ(new conn(30))};
        })();

        var done = new channel<bool>(0);
        ref var g = ref heap<ж<conn>>(Ꮡ(new conn(2)), out var Ꮡg);
        var gʗ1 = g;
        goǃ(gʗ1.shutGo, done);
        func([GoFunc("lateReceivers.func5")] () => {
            Ꮡg.ValueSlot = Ꮡ(new conn(20));
        })();
        ᐸꟷ(done);
        fmt.Println("late receivers body done", p.n, v[0].n, h.c.n, m["a"].n, g.n);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void main() {
    goroutines();
    deferred();
    deferredOperands();
    goOperands();
    deferredCallees();
    goCallees();
    deferredLocalCallees();
    goLocalCallees();
    spreadConversions();
    boxedCallees();
    lateReceivers();
}

} // end main_package
