namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using ꓸꓸꓸuintptr = variadic<uintptr>;

partial class main_package {

partial struct proc {
    internal nint calls;
}

internal static slice<slice<byte>> churn;

internal static void collect() {
    for (nint i = 0; i < 3; i++) {
        for (nint k = 0; k < 2000; k++) {
            churn = append(churn, new slice<byte>(40 + k % 50));
        }

        churn = default;
        runtime.GC();
    }
}

internal static uintptr write(params ꓸꓸꓸuintptr wordsʗp) {
    var words = wordsʗp.sslice();

    collect();
    var sum = (uintptr)0;

    for (nint i = 0; i + 1 < len(words); i += 2) {
        if (words[i] != 0) {
            (@unsafe.Pointer.To<int64>((@unsafe.Pointer)words[i])).Value = (int64)words[i + 1];
        }

        sum += words[i + 1];
    }

    return sum;
}

internal static (uintptr, error) Call(this ref proc p, params ꓸꓸꓸuintptr aʗp) {
    var a = aʗp;

    p.calls++;
    return (write(a.ꓸꓸꓸ), default);
}

internal static uintptr call(uintptr dst, uintptr value) { return write(dst, value); }

internal static void tell(uintptr dst, uintptr value) { write(dst, value); }

internal static T same<T>(T kept, uintptr dst, uintptr value) {
    kept = kept.ΔCopy();

    write(dst, value);
    return kept;
}

internal static void signal(channel<bool> done, uintptr dst, uintptr value) {
    write(dst, value);
    done.ᐸꟷ(true);
}

[global::go.golib.GoInlineLayout(Size = 48, Align = 8), StructLayout(LayoutKind.Explicit, Size = 48)] partial struct Δrecord {
    [FieldOffset(0)] internal int64 a;
    [FieldOffset(8)] internal int64 b;
    [FieldOffset(16)] internal array4<int64> @in;
}

internal static ж<proc> newProc() { return Ꮡ(new proc()); }

internal static slice<int64> fresh() {
    for (nint i = 0; i < 1000; i++) {
        churn = append(churn, new slice<byte>(40));
    }

    churn = default;
    return new slice<int64>(4);
}

internal static uintptr value() { return 100; }

internal static (uintptr, @string) pair(uintptr dst, uintptr value) { return (write(dst, value), "pair"); }

internal static readonly ж<slice<int64>> Ꮡearly = new StaticBox<slice<int64>>(fresh());
internal static ref slice<int64> early => ref ((StaticBox<slice<int64>>)Ꮡearly).ValueSlot;
internal static readonly ж<slice<int64>> Ꮡlate = new StaticBox<slice<int64>>(fresh());
internal static ref slice<int64> late => ref ((StaticBox<slice<int64>>)Ꮡlate).ValueSlot;

internal static uintptr earlyValue = global::go.golib.GoHeldPointer.Until(call((uintptr)global::go.golib.GoHeldPointer.Take(Ꮡ(early, 1), out var ᴋ0), 34), ᴋ0);

internal static (uintptr, @string) tupleᴛ1ʗ = global::go.golib.GoHeldPointer.Until(pair((uintptr)global::go.golib.GoHeldPointer.Take(Ꮡ(late, 2), out var ᴋ1), 35), ᴋ1);
internal static uintptr lateValue = tupleᴛ1ʗ.Item1;
internal static @string lateText = tupleᴛ1ʗ.Item2;

internal static @string label(uintptr n, slice<int64> s) {
    switch (ᐧ) {
    case {} when n == 0: {
        return "zero";
    }
    case {} when global::go.golib.GoHeldPointer.Until(call((uintptr)global::go.golib.GoHeldPointer.Take(Ꮡ(s, 0), out var ᴋ2), 36), ᴋ2) == n: {
        return "first";
    }
    case {} when n > 36 && global::go.golib.GoHeldPointer.Until(call((uintptr)global::go.golib.GoHeldPointer.Take(Ꮡ(s, 1), out var ᴋ3), 37), ᴋ3) == n: {
        return "second";
    }}

    switch (n) {
    case var ᴛ when ᴛ == global::go.golib.GoHeldPointer.Until(call((uintptr)global::go.golib.GoHeldPointer.Take(Ꮡ(s, 2), out var ᴋ4), 38), ᴋ4) || ᴛ == global::go.golib.GoHeldPointer.Until(call((uintptr)global::go.golib.GoHeldPointer.Take(Ꮡ(s, 3), out var ᴋ5), 39), ᴋ5): {
        return "third";
    }}

    return "none";
}

internal static (uintptr n, error err) result(ж<proc> Ꮡp, slice<int64> s) { uintptr n = default; error err = default; GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    defer([GoFunc("result.func1")] () => {
        recover();
    }, ref ᒐ);
    var ᴋ6 = Ꮡ(s, 2);

    var ᴛ1 = p.Call((uintptr)ᴋ6, 14);
    System.GC.KeepAlive(ᴋ6);
    (n, err) = ᴛ1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, err); }

internal static uintptr plain(slice<int64> s) {
    var ᴋ7 = Ꮡ(s, 3);

    var ᴛ2 = call((uintptr)ᴋ7, 15);
    System.GC.KeepAlive(ᴋ7);
    return ᴛ2;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string keptˢ = "kept"u8;

internal static partial void main() {
    var p = newProc();

    ref var s = ref heap<slice<int64>>(fresh(), out var Ꮡs);
    var ᴋ8 = Ꮡ(s, 1);
    p.Call((uintptr)ᴋ8, 5);
    System.GC.KeepAlive(ᴋ8);
    fmt.Println("statement", s);

    s = fresh();
    var ᴋ9 = false ? Ꮡ(s, 0) : default;
    newProc().Call((uintptr)(ᴋ9 = Ꮡ(s, 0)), 6);
    System.GC.KeepAlive(ᴋ9);
    fmt.Println("receiver from a call", s);

    s = fresh();
    var ᴋ10 = Ꮡ(s, 1);
    var ᴋ11 = Ꮡ(s, 3);
    var (n, _) = p.Call((uintptr)ᴋ10, 7, (uintptr)ᴋ11, 8);
    System.GC.KeepAlive(ᴋ10);
    System.GC.KeepAlive(ᴋ11);
    fmt.Println("two pointers", s, n);

    s = fresh();
    var evalᴛ1 = value();
    var evalᴛ2 = fresh();
    var evalᴛ3 = value();
    var ᴋ12 = false ? Ꮡ(s, 1) : default;
    var ᴋ13 = false ? Ꮡ(evalᴛ2, 1) : default;
    p.Call((uintptr)(ᴋ12 = Ꮡ(s, 1)), evalᴛ1, (uintptr)(ᴋ13 = Ꮡ(evalᴛ2, 1)), evalᴛ3);
    System.GC.KeepAlive(ᴋ12);
    System.GC.KeepAlive(ᴋ13);
    fmt.Println("beside calls", s);

    s = fresh();
    var ᴋ14 = Ꮡ(s, 0);
    var (nΔ1, _) = p.Call((uintptr)ᴋ14, 9);
    System.GC.KeepAlive(ᴋ14); if (nΔ1 == 9) {
        fmt.Println("if", s);
    }

    s = fresh();
    var ᴋ15 = Ꮡ(s, 0);
    var ᴋ16 = false ? Ꮡ(s, 1) : default;
    if (call((uintptr)ᴋ15, 10) == 10 && call((uintptr)(ᴋ16 = Ꮡ(s, 1)), 11) == 11) {
        fmt.Println("condition", s);
        System.GC.KeepAlive(ᴋ15);
        System.GC.KeepAlive(ᴋ16);
    }

    s = fresh();
    var ᴋ17 = Ꮡ(s, 2);
    tell((uintptr)ᴋ17, 12);
    System.GC.KeepAlive(ᴋ17);
    fmt.Println("no result", s);

    s = fresh();
    @unsafe.Pointer q = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 3));
    var ᴋ18 = q;
    tell((uintptr)ᴋ18, 13);
    System.GC.KeepAlive(ᴋ18);
    fmt.Println("a pointer variable", s);

    s = fresh();
    (n, _) = result(p, s);
    fmt.Println("named results", s, n);

    s = fresh();
    n = plain(s);
    fmt.Println("result", s, n);

    s = fresh();
    var ᴋ19 = false ? Ꮡ(s, 1) : default;
    var evalᴛ4 = call((uintptr)(ᴋ19 = Ꮡ(s, 1)), 16);
    var ᴋ20 = false ? Ꮡ(s, 0) : default;
    n = call((uintptr)(ᴋ20 = Ꮡ(s, 0)), evalᴛ4);
    System.GC.KeepAlive(ᴋ19);
    System.GC.KeepAlive(ᴋ20);
    fmt.Println("nested", s, n);

    s = fresh();
    for (nint iΔ1 = 0; ; iΔ1++) {
        var ᴋ21 = false ? Ꮡ(s, iΔ1) : default;
        if (!(iΔ1 < 3 && call((uintptr)(ᴋ21 = Ꮡ(s, iΔ1)), 17) == 17)) break;
        System.GC.KeepAlive(ᴋ21);
    }
    fmt.Println("loop condition", s);

    s = fresh();
    nint i = 0;
    var ᴋ22 = Ꮡ(s, 0);
    for (var (nΔ2, _) = p.Call((uintptr)ᴋ22, 18); nΔ2 < 21; ) {
        i++;
        System.GC.KeepAlive(ᴋ22);
        var ᴋ23 = Ꮡ(s, i);
        (nΔ2, _) = p.Call((uintptr)ᴋ23, 18 + (uintptr)i);
        System.GC.KeepAlive(ᴋ23);
    }
    fmt.Println("loop clauses", s);

    s = fresh();
    var pʗ1 = p;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        var evalᴛ5 = value();
        var ᴋ24 = false ? Ꮡ(Ꮡs.ValueSlot, 1) : default;
        defer((ᴛ1, ᴛ2) => { tell(ᴛ1, ᴛ2); System.GC.KeepAlive(ᴋ24); }, (uintptr)(ᴋ24 = Ꮡ(Ꮡs.ValueSlot, 1)), evalᴛ5, ref ᒐ);
        var ᴋ25 = Ꮡ(Ꮡs.ValueSlot, 2);
        var ᴋ26 = Ꮡ(Ꮡs.ValueSlot, 3);
        var pʗ2 = pʗ1;
        defer((ᴛ1, ᴛ2) => { pʗ2.Call(ᴛ1, 28, ᴛ2, 29); System.GC.KeepAlive(ᴋ25); System.GC.KeepAlive(ᴋ26); }, (uintptr)ᴋ25, (uintptr)ᴋ26, ref ᒐ);
        @unsafe.Pointer first = @unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡs.ValueSlot, 0));
        object ᴋ27 = default;
        defer((ᴛ1, ᴛ2) => { tell(ᴛ1, ᴛ2); System.GC.KeepAlive(ᴋ27); }, (uintptr)global::go.golib.GoHeldPointer.Take(@unsafe.MoveTo(@unsafe.Number(first, out var atᴛ1), (uintptr)((atᴛ1 + 7) & ~(uintptr)7)), out ᴋ27), value(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("deferred", s);

    s = fresh();
    @unsafe.Pointer third = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 2));
    var ᴋ28 = false ? @unsafe.Add(third, value() - 92) : default;
    if (s[0] == 1 || call((uintptr)(ᴋ28 = @unsafe.Add(third, value() - 92)), 31) == 31) {
        var ᴋ29 = @unsafe.MoveTo(@unsafe.Number(third, out var atᴛ2), (uintptr)((atᴛ2 - 1) & ~(uintptr)7));
        tell((uintptr)ᴋ29, 32);
        System.GC.KeepAlive(ᴋ28);
        System.GC.KeepAlive(ᴋ29);
    }
    fmt.Println("arithmetic", s);

    s = fresh();
    var done = new channel<bool>(0);
    var ᴋ30 = Ꮡ(Ꮡs.ValueSlot, 0);
    goǃ((ᴛ1, ᴛ2) => { signal(ᴛ1, ᴛ2, 30); System.GC.KeepAlive(ᴋ30); }, done, (uintptr)ᴋ30);
    ᐸꟷ(done);
    fmt.Println("goroutine", s);

    s = fresh();
    var ᴋ31 = false ? Ꮡ(s, 0) : default;
    var ᴋ32 = false ? Ꮡ(s, 1) : default;
    fmt.Println("generic", same(keptˢ, (uintptr)(ᴋ31 = Ꮡ(s, 0)), 31), same<nint>(1, (uintptr)(ᴋ32 = Ꮡ(s, 1)), 32), s);
    System.GC.KeepAlive(ᴋ31);
    System.GC.KeepAlive(ᴋ32);

    s = fresh();
    var words = slice<uintptr>([0, 33]);
    p.Call(words.ꓸꓸꓸ);
    fmt.Println("spread", s, p.calls);

    ref var x = ref heap(new int64(), out var Ꮡx);
    var r = Ꮡ(new Δrecord());
    var ᴋ33 = Ꮡx;
    tell((uintptr)ᴋ33, 22);
    System.GC.KeepAlive(ᴋ33);
    var ᴋ34 = r.Ꮡb;
    tell((uintptr)ᴋ34, 23);
    System.GC.KeepAlive(ᴋ34);
    var ᴋ35 = r.Ꮡin.ΔInlineArray<int64>().at<int64>(2);
    tell((uintptr)ᴋ35, 24);
    System.GC.KeepAlive(ᴋ35);
    var ᴋ36 = r;
    tell((uintptr)ᴋ36, 25);
    System.GC.KeepAlive(ᴋ36);
    var ᴋ37 = (@unsafe.Pointer)default;
    tell((uintptr)ᴋ37, 26);
    System.GC.KeepAlive(ᴋ37);
    fmt.Println("a variable and fields", x, r.Value);

    var pʗ3 = p;
    func([GoFunc("main.func2")] () => {
        var sΔ1 = fresh();
        var ᴋ38 = Ꮡ(sΔ1, 1);
        pʗ3.Call((uintptr)ᴋ38, 27);
        System.GC.KeepAlive(ᴋ38);
        fmt.Println("in a function literal", sΔ1);
    })();

    fmt.Println("package variables", early, earlyValue, late, lateValue, lateText);

    s = fresh();
    fmt.Println("case labels", label(0, s), label(36, s), label(37, s), label(39, s), label(40, s), s);

    fmt.Println("calls", p.calls);
}

} // end main_package
