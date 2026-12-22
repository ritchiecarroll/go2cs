namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint last;
internal static @string lastKey, lastValue;

internal static partial void seq(Func<nint, bool> yield) { _ = yield(6) && yield(7); }
internal static partial void seq2(Func<@string, @string, bool> yield) { _ = yield("a", "b") && yield("c", "d"); }

internal static void plain() {
    // for last = range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([GoFunc("plain-range1")] (nint pᴛ1) => {
        rangeᴛ1.Enter();
        last = pᴛ1;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for lastKey, lastValue = range seq2
    var rangeᴛ2 = new golib.RangeFuncState();
    seq2([GoFunc("plain-range2")] (@string pᴛ2, @string pᴛ3) => {
        rangeᴛ2.Enter();
        (lastKey, lastValue) = (pᴛ2, pᴛ3);
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    fmt.Println(last, lastKey, lastValue);
}

internal static void deferring() { GoFrame ᒐ = default; try {
    main_package.last = 0;
    // range over func on a coroutine: defer in body
    foreach (var iᴛ1 in range<nint>(seq)) {
        main_package.last = iᴛ1;
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), main_package.last, ref ᒐ);
    }
    fmt.Println(main_package.last);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferring2() { GoFrame ᒐ = default; try {
    (main_package.lastKey, main_package.lastValue) = ("", "");
    // range over func on a coroutine: defer in body
    foreach (var (iᴛ1, vᴛ1) in range<@string, @string>(seq2)) {
        main_package.lastKey = iᴛ1;
        main_package.lastValue = vᴛ1;
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), main_package.lastKey, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var (_, vᴛ2) in range<@string, @string>(seq2)) {
        main_package.lastValue = vᴛ2;
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), main_package.lastValue, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var (iᴛ2, _) in range<@string, @string>(seq2)) {
        main_package.lastKey = iᴛ2;
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), main_package.lastKey, ref ᒐ);
    }
    fmt.Println(main_package.lastKey, main_package.lastValue);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void blocking() {
    main_package.last = 0;
    var ch = new channel<nint>(4);
    // range over func on a coroutine: body can park
    foreach (var iᴛ1 in range<nint>(seq)) {
        main_package.last = iᴛ1;
        ch.ᐸꟷ(main_package.last);
    }
    fmt.Println(main_package.last, len(ch));
}

partial struct cell {
    internal nint n;
    internal array<nint> pair = new(2);
}

internal static partial void arrays(/*func(,[2])*/ Func<nint, array<nint>, bool> yield) { _ = yield(1, array<nint>([1, 2])) && yield(2, array<nint>([3, 4])); }

internal static void elements() { GoFrame ᒐ = default; try {
    nint x = 0;
    var c = Ꮡ(new cell());
    var view = c.pair[..];
    var b = slice<byte>("foo"u8);
    var m = new map<@string, nint>{};
    var held = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2);
    var list = slice<nint>([0, 0]);
    // range over func on a coroutine: defer in body
    foreach (var iᴛ1 in range<nint>(seq)) {
        x = iᴛ1;
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), x, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var (iᴛ2, vᴛ1) in range<nint, array<nint>>(arrays)) {
        c.n = iᴛ2;
        c.pair.Assign(vᴛ1);
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), c.pair.Clone(), ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var (iᴛ3, vᴛ2) in range<nint, array<nint>>(arrays)) {
        list[1] = iᴛ3;
        held[((@string)b)] = vᴛ2;
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), held.OrTypedNil(2L), ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var iᴛ4 in range<nint>(seq)) {
        m[((@string)b)] = iᴛ4;
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), m, ref ᒐ);
    }
    b[0] = (byte)'b';
    fmt.Println(x, c.Value, view, list, m, held.OrTypedNil(2L));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pointer(ж<cell> Ꮡp) { GoFrame ᒐ = default; try {
    ref var pΔ1 = ref Ꮡp.DerefOrNull();

    foreach (var iᴛ1 in range([GoFunc("pointer.func1")] (Func<ж<cell>, bool> yield) => {
        _ = yield(Ꮡ(new cell(n: 8))) && yield(Ꮡ(new cell(n: 9)));
    })) {
        Ꮡp = iᴛ1;
        pΔ1 = ref Ꮡp.DerefOrNull();
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), pΔ1.n, ref ᒐ);
    }
    fmt.Println(pΔ1.n);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    plain();
    deferring();
    deferring2();
    blocking();
    elements();
    pointer(Ꮡ(new cell(n: 1)));
}

} // end main_package
