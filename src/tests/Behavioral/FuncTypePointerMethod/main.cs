namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

public delegate nint Counter();

public static void Wrap(this ж<Counter> Ꮡc, nint add) {
    ref var c = ref Ꮡc.DerefOrNull();

    var old = c;
    var oldʗ1 = old;
    c = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*Counter).Wrap.func1")] () => oldʗ1() + add;
}

public static partial nint Value(this Counter c) { return c(); }

public static @string Kind(this ж<Counter> _) { return "counter"; }

public static nint Blank(this ж<Counter> _, nint n) { return n; }

public static partial nint Or(this Counter c, nint n) {
    if (c == nil) {
        return n;
    }
    return c();
}

partial interface wrapper {
    void Wrap(nint _);
    @string Kind();
    nint Blank(nint _);
    nint Or(nint _);
}

public delegate E Step<E>(E _);

public static E /*e*/ Zero<E>(this ж<Step<E>> _) {
    E e = builtin.GoZero<E>();

    return e;
}

partial struct holder {
    internal @string name;
    internal Counter c;
}

internal static nint one() { return 1; }

internal static partial nint viaParam(Counter cʗp) {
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

internal static partial void main() { GoFrame ᒐ = default; try {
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

    ref var zero = ref heap<Counter>(out var Ꮡzero);
    fmt.Println("no name:", Ꮡzero.Kind(), Ꮡzero.Blank(3), (((ж<Counter>)nil)).Kind(), @new<Step<@string>>().Zero() == ""u8);
    var w = ((any)(Ꮡzero))._<wrapper>();
    fmt.Println("nil func behind an interface:", w.Or(8), w.Kind(), w.Blank(4));
    zero = one;
    w.Wrap(6);
    fmt.Println("func behind an interface:", w.Or(8), zero());
    wrapper direct = new Counterжwrapper(@new<Counter>());
    fmt.Println("nil func of new:", direct.Or(9));

    ref var none = ref heap<Counter>(out var Ꮡnone);
    var or = ((Func<ж<Counter>, nint, nint>)([GoWrapper("(*Counter).Or")] (p0, p1) => main_package.Or(builtin.panicwrapRecv(p0, "value method main.Counter.Or called using nil *Counter pointer").ValueSlot, p1)));
    fmt.Println("method expressions of a nil func:", ((Func<Counter, nint, nint>)(main_package.Or))(none, 10), ((Func<ж<Counter>, nint, nint>)([GoWrapper("(*Counter).Or")] (p0, p1) => main_package.Or(builtin.panicwrapRecv(p0, "value method main.Counter.Or called using nil *Counter pointer").ValueSlot, p1)))(Ꮡnone, 11), or(Ꮡnone, 12), or(Ꮡc, 13));
    var orʗ1 = or;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("of a nil pointer:", recover());
        }, ref ᒐ);
        orʗ1(nil, 14);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    [GoFunc("main.func2")] void inc() {
        Ꮡc.Wrap(1);
    }
    inc();
    inc();
    fmt.Println("closure:", c());

    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
        fmt.Println("deferred read:", Ꮡc.ValueSlot());
    }, ref ᒐ);
    defer(Ꮡc.Wrap, (nint)7, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
