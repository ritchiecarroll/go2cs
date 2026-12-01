namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static slice<@string> ttrace;

internal static void tnote(@string s) { ttrace = append(ttrace, s); }

internal static void tflush(@string label) {
    fmt.Printf("%s: %s\n"u8, label, strings.Join(ttrace, ","));
    ttrace = default;
}

partial struct tval {
    internal nint n;
}

internal static void m(this tval t, nint a, nint b) { tnote(fmt.Sprint("m", t.n, a + b)); }
internal static void pm(this ref tval t, nint a, nint b) { tnote(fmt.Sprint("pm", t.n, a + b)); }

partial struct tholder {
    internal Action<nint, nint> fn;
}

internal static (nint, nint) tg() {
    tnote("g");
    return (1, 2);
}

internal static nint tidx() {
    tnote("idx");
    return 0;
}

internal static tval tgv = new tval(1);
internal static ж<tval> tgp = Ꮡ(new tval(1));
internal static Action<nint, nint> tgf = [GoFunc("init.func2")] (nint a, nint b) => {
    tnote(fmt.Sprint("gf1 ", a + b));
};

internal static void tdefers() {
    GoFrame ᒐ = default;
    try {
        defer((ᴛ0, ᴛ1) => ᴛ0.m(ᴛ1.Item1, ᴛ1.Item2), tgv, tg(), ref ᒐ);
        tgv = new tval(9);
        var arr = slice<tval>([new(1), new(2)]);
        nint i = 0;
        var arrʗ1 = arr;
        defer((ᴛ0, ᴛ1) => ᴛ0.m(ᴛ1.Item1, ᴛ1.Item2), arrʗ1[i], tg(), ref ᒐ);
        i++;
        defer((ᴛ0, ᴛ1) => ᴛ0.pm(ᴛ1.Item1, ᴛ1.Item2), tgp, tg(), ref ᒐ);
        tgp = Ꮡ(new tval(9));
        defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2), tgf, tg(), ref ᒐ);
        tgf = [GoFunc("tdefers.func1")] (nint a, nint b) => {
            tnote(fmt.Sprint("gf2 ", a + b));
        };

        var fns = new Action<nint, nint>[]{[GoFunc("tdefers.func2")] (nint a, nint b) => {
            tnote(fmt.Sprint("fn0 ", a + b));
        }, [GoFunc("tdefers.func3")] (nint a, nint b) => {
            tnote(fmt.Sprint("fn1 ", a + b));
        }}.slice();
        nint j = 0;
        var fnsʗ1 = fns;
        defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2), fnsʗ1[j], tg(), ref ᒐ);
        j = 1;
        var h = Ꮡ(new tholder(fn: [GoFunc("tdefers.func4")] (nint a, nint b) => {
            tnote(fmt.Sprint("h1 ", a + b));
        }));
        var hʗ1 = h;
        defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2), hʗ1.fn, tg(), ref ᒐ);
        h.fn = [GoFunc("tdefers.func5")] (nint a, nint b) => {
            tnote(fmt.Sprint("h2 ", a + b));
        };
        var arrʗ2 = arr;
        defer((ᴛ0, ᴛ1) => ᴛ0.m(ᴛ1.Item1, ᴛ1.Item2), arrʗ2[tidx()], tg(), ref ᒐ);
        ref var lv = ref heap<tval>(new tval(1), out var Ꮡlv);
        var lvʗ1 = lv;
        defer(ᴛ1 => lvʗ1.m(ᴛ1.Item1, ᴛ1.Item2), tg(), ref ᒐ);
        lv = new tval(9);
        var lf = [GoFunc("tdefers.func6")] (nint a, nint b) => {
            tnote(fmt.Sprint("lf1 ", a + b));
        };
        var lfʗ1 = lf;
        defer(ᴛ1 => lfʗ1(ᴛ1.Item1, ᴛ1.Item2), tg(), ref ᒐ);
        lf = [GoFunc("tdefers.func7")] (nint a, nint b) => {
            tnote(fmt.Sprint("lf2 ", a + b));
        };
        tnote("body");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static tval tgo = new tval(1);

internal static channel<EmptyStruct> trelease;
internal static channel<EmptyStruct> tdone;

internal static void gom(this tval t, nint a, nint b) {
    ᐸꟷ(trelease);
    tnote(fmt.Sprint("gom", t.n, a + b));
    close(tdone);
}

internal static nint tf(nint a, nint b) {
    tnote("f");
    return a + b;
}

internal static nint th() {
    tnote("h");
    return 3;
}

internal static nint tk() {
    tnote("k");
    return 4;
}

internal static bool tp() {
    tnote("p");
    return true;
}

internal static void tuse(bool b, nint n) { tnote(fmt.Sprint("use ", b, n)); }

internal static partial void targs() {
    GoFrame ᒐ = default;
    try {
        var evalᴛ1 = th();
        var (ᴛ1, ᴛ2) = tg();
        defer([GoFunc("targs.func1")] (bool b) => {
            tnote(fmt.Sprint("lit ", b));
        }, evalᴛ1 == tf(ᴛ1, ᴛ2), ref ᒐ);
        var evalᴛ2 = th();
        var (ᴛ3, ᴛ4) = tg();
        defer(tuse, evalᴛ2 == tf(ᴛ3, ᴛ4), tk(), ref ᒐ);
        ref var lt = ref heap<tval>(new tval(7), out var Ꮡlt);
        var (ᴛ5, ᴛ6) = tg();
        var ltʗ1 = lt;
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.m(ᴛ1, ᴛ2), ltʗ1, tf(ᴛ5, ᴛ6), 1, ref ᒐ);
        (trelease, tdone) = (new channel<EmptyStruct>(0), new channel<EmptyStruct>(0));
        close(trelease);
        var evalᴛ3 = th();
        var (ᴛ7, ᴛ8) = tg();
        goǃ([GoFunc("targs.func2")] (bool b) => {
            tnote(fmt.Sprint("go ", b));
            close(tdone);
        }, evalᴛ3 == tf(ᴛ7, ᴛ8) && tp());
        ᐸꟷ(tdone);
        tnote("body");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void printThunkSpreads() {
    tdefers();
    tflush("deferred spreads");
    targs();
    tflush("spread in an argument");

    (trelease, tdone) = (new channel<EmptyStruct>(0), new channel<EmptyStruct>(0));
    goǃ((ᴛ0, ᴛ1) => ᴛ0.gom(ᴛ1.Item1, ᴛ1.Item2), tgo, tg());
    tgo = new tval(9);
    close(trelease);
    ᐸꟷ(tdone);
    tflush("spawned spread");
}

} // end main_package
