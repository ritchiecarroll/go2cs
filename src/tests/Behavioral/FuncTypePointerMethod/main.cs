namespace go;

using fmt = fmt_package;

partial class main_package {

public delegate nint Counter();

public static void Wrap(this ж<Counter> Ꮡc, nint add) {
    ref var c = ref Ꮡc.DerefOrNull();

    var old = c;
    var oldʗ1 = old;
    c = [GoFunc("(*Counter).Wrap.func1")] () => oldʗ1() + add;
}

public static nint Value(this Counter c) { return c(); }

partial struct holder {
    internal @string name;
    internal Counter c;
}

internal static nint one() { return 1; }

internal static nint viaParam(Counter cʗp) {
    ref var c = ref heap(cʗp, out var Ꮡc);

    Ꮡc.Wrap(10);
    return c();
}

internal static Counter /*c*/ viaResult() {
    ref var c = ref heap<Counter>(out var Ꮡc);

    c = one;
    Ꮡc.Wrap(20);
    return c;
}

internal static void viaPointer(ж<Counter> p) {
    p.Wrap(30);
}

internal static void viaDeref(ж<Counter> p) {
    p.nilcheck().Wrap(2);
    p.nilcheck().Wrap(3);
}

internal static void main() {
    GoFrame ᒐ = default;
    try {
        ref var c = ref heap<Counter>(out var Ꮡc);

        c = one;
        Ꮡc.Wrap(100);
        fmt.Println("local:", c(), c.Value());

        var wrap = Ꮡc.Wrap;
        wrap(1000);
        fmt.Println("method value:", c());

        viaPointer(Ꮡc);
        fmt.Println("through a pointer:", c());

        viaDeref(Ꮡc);
        var pc = Ꮡc;
        pc.nilcheck().Wrap(4);
        fmt.Println("through a dereference:", c());

        fmt.Println("parameter:", viaParam(new Counter(one)), "caller's unchanged:", c());
        fmt.Println("named result:", viaResult()());

        ref var h = ref heap<holder>(new holder(name: "h", c: new Counter(one)), out var Ꮡh);
        Ꮡh.Ꮡc.Wrap(5);
        var evalᴛ1 = h.c();
        fmt.Println("field:", h.name, evalᴛ1);

        [GoFunc("main.func1")] void inc() {
            Ꮡc.Wrap(1);
        }
        inc();
        inc();
        fmt.Println("closure:", c());

        defer([GoFunc("main.func2")] () => {
            fmt.Println("deferred read:", Ꮡc.ValueSlot());
        }, ref ᒐ);
        defer(Ꮡc.Wrap, (nint)7, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

} // end main_package
