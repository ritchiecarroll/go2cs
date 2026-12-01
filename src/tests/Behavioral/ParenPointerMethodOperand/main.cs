namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct S {
    internal nint n;
}

public static void Inc(this ref S s) { s.n++; }
public static nint Val(this S s) { return s.n; }

partial struct C {
    internal S x;
}

internal static ж<S> get(this ж<C> Ꮡc) { return Ꮡc.Ꮡx; }
internal static void bump(this ref C c) { c.x.n += 10; }
internal static nint val(this C c) { return c.x.n; }

internal static readonly ж<C> Ꮡg = new StaticBox<C>(default(C));
internal static ref C g => ref ((StaticBox<C>)Ꮡg).ValueSlot;

internal static void recv(this ref C c) {
    (c).get().Inc();
    ((c)).bump();
}

internal static nint param(C pʗp) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    (p).get().Inc();
    ((p)).x.Inc();
    return p.x.n;
}

internal static nint viaValue(this C c) {
    (c).bump();
    return c.x.n;
}

internal static nint /*n*/ deferred() {
    nint n = default;
    GoFrame ᒐ = default;
    try {
        ref var r = ref heap<C>(new C(), out var Ꮡr);
        defer([GoFunc("deferred.func1")] () => {
            n = Ꮡr.Value.x.n;
        }, ref ᒐ);
        defer(Ꮡ((Ꮡr.Value)).bump, ref ᒐ);
        (r).x.n = 1;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return n;
}

internal static void main() {
    ref var r = ref heap<C>(new C(x: new S(n: 1)), out var Ꮡr);
    ((r).get().Value).Inc();
    fmt.Println("paren", r.x.n);

    (r).get().Inc();
    ((r)).get().Inc();
    (r).bump();
    fmt.Println("local", r.x.n);

    (r.x).Inc();
    (r).x.Inc();
    fmt.Println("value", (r).val(), (r.x).Val(), r.x.n);

    (g).get().Inc();
    (g).bump();
    fmt.Println("pkgvar", g.x.n);

    (Ꮡr.get()).Inc();
    fmt.Println("call", r.x.n);

    var q = Ꮡr;
    (q).get().Inc();
    q.recv();
    var evalᴛ1 = param(r);
    var evalᴛ2 = r.viaValue();
    fmt.Println("pointer", r.x.n, evalᴛ1, evalᴛ2, r.x.n);

    ref var arr = ref heap<array<C>>(new C[]{}.array(2), out var Ꮡarr);
    (arr[1]).get().Inc();
    (arr[1]).bump();
    (arr)[1].bump();
    fmt.Println("array", arr[1].x.n);

    var sl = slice<C>([new()]);
    (sl[0]).bump();
    fmt.Println("slice", sl[0].x.n);

    var f = Ꮡ((r)).bump;
    f();
    fmt.Println("methodvalue", r.x.n);

    fmt.Println("defer", deferred());

    S s = default;
    (s).Inc();
    fmt.Println("plain", s.n);
}

} // end main_package
