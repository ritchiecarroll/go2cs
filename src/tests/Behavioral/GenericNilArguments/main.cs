namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct cell {
    internal nint n;
}

internal static void report(@string what) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    fmt.Println(what, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void store<T>(ref T p, T x) { GoFrame ᒐ = default; try {
    x = x.ΔCopy();

    defer(() => report("store"), ref ᒐ, recovers: true);
    assign(ref p, x);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void isNil<T>(@string what, ж<T> Ꮡp, T x) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp != nil) {
        assign(ref p, x);
    }
    fmt.Println(what, Ꮡp == nil);
}

internal static void signal<T>(ref T p, T x, channel<bool> done) { GoFrame ᒐ = default; try {
    x = x.ΔCopy();

    var doneʗ1 = done;
    defer([GoFunc("signal[...].func1")] () => {
        doneʗ1.ᐸꟷ(recover() != nil);
    }, ref ᒐ);
    assign(ref p, x);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void both<A, B>(ж<A> Ꮡa, ж<B> Ꮡb, A x, B y) {
    x = x.ΔCopy();
    y = y.ΔCopy();
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    fmt.Println(Ꮡa == nil, Ꮡb == nil, (x.ΔCopy()).OrTypedNilOf(), (y.ΔCopy()).OrTypedNilOf());
    if (Ꮡa != nil) {
        assign(ref a, x);
    }
    if (Ꮡb != nil) {
        assign(ref b, y);
    }
}

internal static T firstOf<T>(/*[2]*/ ж<array<T>> Ꮡa, T or) {
    or = or.ΔCopy();
    ref var a = ref Ꮡa.DerefOrNull();

    if (Ꮡa == nil) {
        return or;
    }
    return a[0].ΔCopy();
}

internal static (nint, nint, T) sizes<T>(/*[3][2]*/ ж<array<array<T>>> a, T or) {
    or = or.ΔCopy();

    return (/* len(a) */ (nint)3, /* len(a[0]) */ (nint)2, or);
}

internal static void fill<T>(ref array<T> a, T x) { GoFrame ᒐ = default; try {
    x = x.ΔCopy();

    defer(() => report("fill"), ref ᒐ, recovers: true);
    assign(ref a[1], x);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct set<T> {
    internal slice<T> items;
}

internal static void put<T>(this ref set<T> s, ж<T> Ꮡp, T x) {
    x = x.ΔCopy();
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp != nil) {
        assign(ref p, x);
    }
    s.items = append(s.items, x.ΔCopy());
}

internal static void pair<T>(this ref set<T> s, /*[2]*/ ж<array<T>> Ꮡa, T x) {
    x = x.ΔCopy();
    ref var a = ref Ꮡa.DerefOrNull();

    if (Ꮡa != nil) {
        assign(ref a[0], x);
    }
    s.items = append(s.items, x.ΔCopy(), x.ΔCopy());
}

internal static void within<T>(T x) { GoFrame ᒐ = default; try {
    x = x.ΔCopy();

    defer((ᴛ1, ᴛ2) => isNil("within", ᴛ1, ᴛ2), nil, x.ΔCopy(), ref ᒐ);
    defer((ᴛ1, ᴛ2) => store(ref ᴛ1.DerefOrNull(), ᴛ2), (ж<T>)(nil), x.ΔCopy(), ref ᒐ);
    fmt.Println((firstOf(ж<array<T>>.NilBoxOfDims(2L), x)).OrTypedNilOf());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferred() { GoFrame ᒐ = default; try {
    ref var n = ref heap<nint>(1, out var Ꮡn);
    defer([GoFunc("deferred.func1")] () => {
        fmt.Println("n", Ꮡn.Value);
    }, ref ᒐ);
    defer(ᴛ1 => store<nint>(ref ᴛ1.DerefOrNull(), 1), (ж<nint>)(nil), ref ᒐ);
    defer(ᴛ1 => store(ref ᴛ1.DerefOrNull(), (@string)"s"), (ж<@string>)(nil), ref ᒐ);
    defer((ᴛ1, ᴛ2) => store(ref ᴛ1.DerefOrNull(), ᴛ2), (ж<cell>)(nil), new cell(2), ref ᒐ);
    defer(ᴛ1 => store(ref ᴛ1.DerefOrNull(), 2.5D), (ж<float64>)(nil), ref ᒐ);
    defer(ᴛ1 => store<any>(ref ᴛ1.DerefOrNull(), (nint)3), (ж<any>)(nil), ref ᒐ);
    defer(ᴛ1 => store(ref ᴛ1.DerefOrNull(), 4), Ꮡn, ref ᒐ);
    defer(ᴛ1 => isNil<nint>("int", ᴛ1, 5), nil, ref ᒐ);
    defer((ᴛ1, ᴛ2) => both(ᴛ1, ᴛ2, (@string)"a", 6), nil, Ꮡn, ref ᒐ);
    defer((ᴛ1, ᴛ2, ᴛ3) => both(ᴛ1, ᴛ2, 7, ᴛ3), Ꮡn, nil, new cell(8), ref ᒐ);
    defer(ᴛ1 => fill<nint>(ref ᴛ1.DerefOrNull(), 9), (ж<array<nint>>)(ж<array<nint>>.NilBoxOfDims(2L)), ref ᒐ);
    defer(ᴛ1 => fill(ref ᴛ1.DerefOrNull(), (@string)"f"), (ж<array<@string>>)(ж<array<@string>>.NilBoxOfDims(2L)), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    deferred();
    within<nint>(10);
    within((@string)"w");

    var done = new channel<bool>(0);
    goǃ((ᴛ1, ᴛ2) => signal<nint>(ref ᴛ1.DerefOrNull(), 1, ᴛ2), (ж<nint>)(nil), done);
    fmt.Println("go", ᐸꟷ(done));
    goǃ((ᴛ1, ᴛ2, ᴛ3) => signal(ref ᴛ1.DerefOrNull(), ᴛ2, ᴛ3), (ж<cell>)(nil), new cell(1), done);
    fmt.Println("go", ᐸꟷ(done));

    fmt.Println(firstOf<nint>(ж<array<nint>>.NilBoxOfDims(2L), 11), firstOf(ж<array<@string>>.NilBoxOfDims(2L), (@string)"e"), firstOf(ж<array<cell>>.NilBoxOfDims(2L), new cell(12)), firstOf(Ꮡ(array<nint>([13, 14])), 15));
    fmt.Println(firstOf<any>(ж<array<any>>.NilBoxOfDims(2L), (nint)16), firstOf(ж<array<slice<nint>>>.NilBoxOfDims(2L), slice<nint>([17])));
    var (ᴛ1, ᴛ2, ᴛ3) = sizes<nint>(ж<array<array<nint>>>.NilBoxOfDims(3L, 2L), 18);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    fill<nint>(ref ((ж<array<nint>>)default).DerefOrNull(), 19);

    var s = Ꮡ(new set<nint>());
    s.put(nil, 20);
    s.pair(ж<array<nint>>.NilBoxOfDims(2L), 21);
    var sʗ1 = s;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        var sʗ2 = sʗ1;
        defer(sʗ2.put, (ж<nint>)(nil), (nint)22, ref ᒐ);
        var sʗ3 = sʗ1;
        defer(sʗ3.pair, (ж<array<nint>>)(ж<array<nint>>.NilBoxOfDims(2L)), (nint)23, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(s.items);
}

} // end main_package
