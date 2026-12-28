namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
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

partial struct Δrecord {
    internal int64 a, b;
    internal array<int64> @in = new(4);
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

internal static (uintptr n, error err) result(ж<proc> Ꮡp, slice<int64> s) { uintptr n = default; error err = default; GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    defer([GoFunc("result.func1")] () => {
        recover();
    }, ref ᒐ);
    (n, err) = p.Call((uintptr)Ꮡ(s, 2), 14);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, err); }

internal static uintptr plain(slice<int64> s) {
    return call((uintptr)Ꮡ(s, 3), 15);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string keptˢ = "kept"u8;

internal static partial void main() {
    var p = newProc();

    ref var s = ref heap<slice<int64>>(fresh(), out var Ꮡs);
    p.Call((uintptr)Ꮡ(s, 1), 5);
    fmt.Println("statement", s);

    s = fresh();
    newProc().Call((uintptr)Ꮡ(s, 0), 6);
    fmt.Println("receiver from a call", s);

    s = fresh();
    var (n, _) = p.Call((uintptr)Ꮡ(s, 1), 7, (uintptr)Ꮡ(s, 3), 8);
    fmt.Println("two pointers", s, n);

    s = fresh();
    var evalᴛ1 = value();
    var evalᴛ2 = fresh();
    var evalᴛ3 = value();
    p.Call((uintptr)Ꮡ(s, 1), evalᴛ1, (uintptr)Ꮡ(evalᴛ2, 1), evalᴛ3);
    fmt.Println("beside calls", s);

    s = fresh();
    var (nΔ1, _) = p.Call((uintptr)Ꮡ(s, 0), 9); if (nΔ1 == 9) {
        fmt.Println("if", s);
    }

    s = fresh();
    if (call((uintptr)Ꮡ(s, 0), 10) == 10 && call((uintptr)Ꮡ(s, 1), 11) == 11) {
        fmt.Println("condition", s);
    }

    s = fresh();
    tell((uintptr)Ꮡ(s, 2), 12);
    fmt.Println("no result", s);

    s = fresh();
    @unsafe.Pointer q = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 3));
    tell((uintptr)q, 13);
    fmt.Println("a pointer variable", s);

    s = fresh();
    (n, _) = result(p, s);
    fmt.Println("named results", s, n);

    s = fresh();
    n = plain(s);
    fmt.Println("result", s, n);

    s = fresh();
    var evalᴛ4 = call((uintptr)Ꮡ(s, 1), 16);
    n = call((uintptr)Ꮡ(s, 0), evalᴛ4);
    fmt.Println("nested", s, n);

    s = fresh();
    for (nint iΔ1 = 0; iΔ1 < 3 && call((uintptr)Ꮡ(s, iΔ1), 17) == 17; iΔ1++) {
    }
    fmt.Println("loop condition", s);

    s = fresh();
    nint i = 0;
    for (var (nΔ2, _) = p.Call((uintptr)Ꮡ(s, 0), 18); nΔ2 < 21; (nΔ2, _) = p.Call((uintptr)Ꮡ(s, i), 18 + (uintptr)i)) {
        i++;
    }
    fmt.Println("loop clauses", s);

    s = fresh();
    var pʗ1 = p;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        var evalᴛ5 = value();
        defer(tell, (uintptr)Ꮡ(Ꮡs.ValueSlot, 1), evalᴛ5, ref ᒐ);
        var pʗ2 = pʗ1;
        defer((ᴛ1, ᴛ2) => pʗ2.Call(ᴛ1, 28, ᴛ2, 29), (uintptr)Ꮡ(Ꮡs.ValueSlot, 2), (uintptr)Ꮡ(Ꮡs.ValueSlot, 3), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("deferred", s);

    s = fresh();
    var done = new channel<bool>(0);
    goǃ((ᴛ1, ᴛ2) => signal(ᴛ1, ᴛ2, 30), done, (uintptr)Ꮡ(Ꮡs.ValueSlot, 0));
    ᐸꟷ(done);
    fmt.Println("goroutine", s);

    s = fresh();
    fmt.Println("generic", same(keptˢ, (uintptr)Ꮡ(s, 0), 31), same<nint>(1, (uintptr)Ꮡ(s, 1), 32), s);

    s = fresh();
    var words = slice<uintptr>([0, 33]);
    p.Call(words.ꓸꓸꓸ);
    fmt.Println("spread", s, p.calls);

    ref var x = ref heap(new int64(), out var Ꮡx);
    var r = Ꮡ(new Δrecord());
    tell((uintptr)Ꮡx, 22);
    tell((uintptr)r.Ꮡb, 23);
    tell((uintptr)r.at(main_package.Δrecord.Ꮡin, 2), 24);
    tell((uintptr)r, 25);
    tell((uintptr)(@unsafe.Pointer)default, 26);
    fmt.Println("a variable and fields", x, (r).GoValue());

    var pʗ3 = p;
    func([GoFunc("main.func2")] () => {
        var sΔ1 = fresh();
        pʗ3.Call((uintptr)Ꮡ(sΔ1, 1), 27);
        fmt.Println("in a function literal", sΔ1);
    })();

    fmt.Println("calls", p.calls);
}

} // end main_package
