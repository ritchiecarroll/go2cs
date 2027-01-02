namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct pt {
    internal nint a, b;
}

internal static void show(nint v) { fmt.Println("int", v); }
internal static void showPoint(pt s) { fmt.Println("point", s); }
internal static void showAny(any v) { fmt.Println("any", v); }

internal static void showAll(@string tag, params ꓸꓸꓸnint vʗp) {
    var v = vʗp.slice();

    fmt.Println(tag, v);
}

internal static void showPair(nint a, nint b) { fmt.Println("pair", a, b); }
internal static void through(ref nint p) { fmt.Println("through", p); }
internal static void through2(ref ж<nint> q) { fmt.Println("through2", q.Value); }
internal static (nint, nint) pair(nint p) { return (p, p + 1); }

internal static void method(this ж<pt> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    defer(showPoint, s, ref ᒐ);
    s.a = 9;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void one(ref nint p) { GoFrame ᒐ = default; try {
    defer(show, p, ref ᒐ);
    p = 2;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void two(ref ж<nint> pp) { GoFrame ᒐ = default; try {
    defer(show, pp.Value, ref ᒐ);
    defer(ᴛ1 => through(ref ᴛ1.DerefOrNull()), pp, ref ᒐ);
    pp.Value = 3;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void three(ref ж<ж<nint>> pp) { GoFrame ᒐ = default; try {
    defer(show, pp.ValueSlot.Value, ref ᒐ);
    defer(ᴛ1 => through(ref ᴛ1.DerefOrNull()), pp.ValueSlot, ref ᒐ);
    defer(ᴛ1 => through2(ref ᴛ1.DerefOrNull()), pp, ref ᒐ);
    pp.ValueSlot.Value = 4;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void structure(ref pt s) { GoFrame ᒐ = default; try {
    defer(showPoint, s, ref ᒐ);
    s.a = 7;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void boxed(ref nint p) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => showAny(ᴛ1), p, ref ᒐ);
    p = 11;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void variadic(ref nint p) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => showAll("variadic", ᴛ1, 2), p, ref ᒐ);
    p = 12;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void expression(ref nint p) { GoFrame ᒐ = default; try {
    defer(show, p + 1, ref ᒐ);
    p = 13;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void parens(ref nint p) { GoFrame ᒐ = default; try {
    defer(show, (p), ref ᒐ);
    p = 14;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void spread(ref nint p) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => showPair(ᴛ1.Item1, ᴛ1.Item2), pair(p), ref ᒐ);
    p = 15;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void literal(ref nint p) { GoFrame ᒐ = default; try {
    defer([GoFunc("literal.func1")] (nint v) => {
        fmt.Println("literal", v);
    }, p, ref ᒐ);
    p = 16;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void Δarray(ref array<nint> p) { GoFrame ᒐ = default; try {
    defer(show, (p)[1], ref ᒐ);
    p[1] = 6;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void Δslice(ref slice<nint> p) { GoFrame ᒐ = default; try {
    defer(show, (p)[0], ref ᒐ);
    p = [8];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void function(ref Action<nint> f) { GoFrame ᒐ = default; try {
    defer(f, (nint)3, ref ᒐ);
    f = [GoFunc("function.func1")] (nint _) => {
        fmt.Println("the new function");
    };
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void slot(ref ж<ж<nint>> pp) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => through(ref ᴛ1.DerefOrNull()), pp.ValueSlot, ref ᒐ);
    ref var y = ref heap<nint>(77, out var Ꮡy);
    pp.ValueSlot = Ꮡy;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void captured(ж<nint> p) { GoFrame ᒐ = default; try {
    defer(show, p.Value, ref ᒐ);
    func([GoFunc("captured.func1")] () => {
        p.Value = 17;
    })();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void @null(ref nint p) { GoFrame ᒐ = default; try {
    defer(show, p, ref ᒐ);
    fmt.Println("not reached");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void recovered() { GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        fmt.Println("recovered", recover() != nil);
    }, ref ᒐ);
    @null(ref ((ж<nint>)default).DerefOrNull());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void goOne(ref nint p, channel<bool> done) {
    var doneʗ1 = done;
    goǃ([GoFunc("goOne.func1")] (nint v) => {
        show(v);
        doneʗ1.ᐸꟷ(true);
    }, p);
    p = 21;
}

internal static partial void goTwo(ref ж<nint> pp, channel<bool> done) {
    var doneʗ1 = done;
    goǃ([GoFunc("goTwo.func1")] (ж<nint> p) => {
        through(ref (p).DerefOrNull());
        doneʗ1.ᐸꟷ(true);
    }, pp);
}

internal static partial void goThree(ref ж<ж<nint>> pp, channel<bool> done) {
    var doneʗ1 = done;
    goǃ([GoFunc("goThree.func1")] (ж<ж<nint>> q, nint v) => {
        through2(ref (q).DerefOrNull());
        show(v);
        doneʗ1.ᐸꟷ(true);
    }, pp, pp.ValueSlot.Value);
}

internal static partial void main() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
    ref var q = ref heap<ж<ж<nint>>>(Ꮡp, out var Ꮡq);
    one(ref (p).DerefOrNull());
    two(ref (q).DerefOrNull());
    three(ref q);
    ref var s = ref heap<pt>(new pt(1, 2), out var Ꮡs);
    Ꮡs.method();
    structure(ref s);
    boxed(ref (p).DerefOrNull());
    variadic(ref (p).DerefOrNull());
    expression(ref (p).DerefOrNull());
    parens(ref (p).DerefOrNull());
    spread(ref (p).DerefOrNull());
    literal(ref (p).DerefOrNull());
    var arr = array<nint>([4, 5]);
    Δarray(ref arr);
    ref var sl = ref heap<slice<nint>>(slice<nint>([6]), out var Ꮡsl);
    Δslice(ref sl);
    ref var f = ref heap<Action<nint>>([GoFunc("main.func1")] (nint v) => {
        fmt.Println("function", v);
    }, out var Ꮡf);
    function(ref f);
    f(0);
    captured(p);
    recovered();

    var done = new channel<bool>(0);
    goOne(ref (p).DerefOrNull(), done);
    ᐸꟷ(done);
    goTwo(ref (q).DerefOrNull(), done);
    ᐸꟷ(done);
    goThree(ref q, done);
    ᐸꟷ(done);

    slot(ref q);
    fmt.Println("after", p.Value, x, s, arr, sl);
}

} // end main_package
