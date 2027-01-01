namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using go.sync;
using ꓸꓸꓸatomicꓸInt64 = variadic<go.sync.atomic_package.Int64>;
using ꓸꓸꓸpackInner = variadic<main_package.packInner>;
using ꓸꓸꓸpackItem = variadic<main_package.packItem>;
using ꓸꓸꓸpackText = variadic<main_package.packText>;
using ꓸꓸꓸsyncꓸMutex = variadic<sync_package.Mutex>;
using ꓸꓸꓸжpackItem = variadic<ж<main_package.packItem>>;

partial class main_package {

partial struct packInner {
    internal nint k;
}

internal static ж<packInner> up(this ж<packInner> Ꮡi) {
    ref var i = ref Ꮡi.DerefOrNull();

    i.k++;
    return Ꮡi;
}

internal static void add(this ref packInner i) { i.k += 5; }

partial struct packItem {
    internal nint n;
    internal Δsync.Mutex mu;
    internal atomic.Int32 at;
    internal array<packInner> @in = new(2);
    /*embed*/ internal packInner packInner;
    internal packText b;
}
partial struct packText {
    internal slice<@string> s;
}

internal static ж<packText> w(this ж<packText> Ꮡb, @string s) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.s = append(b.s, s);
    return Ꮡb;
}

internal static void inc(this ref packItem c) { c.n++; }

internal static Action @lock(this ж<packItem> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    return Ꮡc.Ꮡmu.Unlock;
}

internal static nint g1(params ꓸꓸꓸpackItem @inʗp) { GoFrame ᒐ = default; try {
    var @in = @inʗp.slice();

    var inʗ1 = @in;
    defer(Ꮡ(inʗ1, 0).inc, ref ᒐ);
    return @in[0].n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint g2(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    Ꮡ(@in, 0).Ꮡmu.Lock();
    @in[0].n++;
    Ꮡ(@in, 0).Ꮡmu.Unlock();
    return @in[0].n;
}

internal static nint g3(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    Ꮡ(@in, 0).of(packItem.Ꮡat).Add(3);
    var evalᴛ1 = Ꮡ(@in, 0).of(packItem.Ꮡat).Load();
    Ꮡ(@in, 0).of(packItem.Ꮡat).Store(evalᴛ1 + 1);
    return (nint)Ꮡ(@in, 0).of(packItem.Ꮡat).Load();
}
internal static nint g4(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    Ꮡ(@in, 0).at(packItem.Ꮡin, 1).up();
    @in[0].@in[1].add();
    Ꮡ(@in, 0).of(packItem.ᏑpackInner).up();
    return @in[0].@in[1].k * 10 + @in[0].k;
}

internal static partial nint g5(params ꓸꓸꓸpackItem @inʗp) { GoFrame ᒐ = default; try {
    var @in = @inʗp.slice();

    var inʗ1 = @in;
    defer(Ꮡ(inʗ1, 0).@lock(), ref ᒐ);
    Ꮡ(@in, 0).Ꮡb.w("a").w("b");
    return len(@in[0].b.s);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial nint g6(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    var done = new channel<nint>(0);
    var doneʗ1 = done;
    var inʗ1 = @in;
    goǃ([GoFunc("g6.func1")] () => {
        inʗ1[0].inc();
        doneʗ1.ᐸꟷ(1);
    });
    return ᐸꟷ(done) + @in[0].n;
}

internal static nint g7(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    @in[0].inc();
    (Ꮡ(@in, 0)).inc();
    ((Action<ж<packItem>>)(main_package.inc))(Ꮡ(@in, 0));
    return @in[0].n;
}

internal static nint g8(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.sslice();

    (@in[0].@in[0], @in[0].@in[1].k) = (new packInner(3), 4);
    @in[0].n += 2;
    return @in[0].@in[0].k * 10 + @in[0].@in[1].k + @in[0].n;
}
internal static nint g9(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    foreach (var i in range(len(@in))) {
        @in[i].inc();
        Ꮡ(@in, i).of(packItem.ᏑpackInner).up().add();
    }
    nint s = 0;
    foreach (var i in range(len(@in))) {
        s += @in[i].n + @in[i].k;
    }
    return s;
}
internal partial interface g10_P<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    void inc();
}

internal static partial T g10<T, PΔg10_P>(params variadic<T> @inʗp)
    /* where P : g10_P<T> (erased: P renders as ж<T>) */
    where PΔg10_P : struct, g10_PΔshape<ж<T>, T>
{
    var @in = @inʗp.slice();

    PΔg10_P.inc(Ꮡ(@in, 0));
    return @in[0].ΔCopy();
}

internal static bool g11(params ꓸꓸꓸsyncꓸMutex @inʗp) {
    var @in = @inʗp.slice();

    Ꮡ(@in, 0).Lock();
    return !Ꮡ(@in, 0).TryLock();
}

internal static int64 g12(params ꓸꓸꓸatomicꓸInt64 @inʗp) {
    var @in = @inʗp.slice();

    return Ꮡ(@in, 0).Add(4) + Ꮡ(@in, 0).Load();
}

internal static @string g13(params ꓸꓸꓸpackText @inʗp) {
    var @in = @inʗp.slice();

    return fmt.Sprint(Ꮡ(@in, 0).w("x").w("y").s, @in[0].s);
}

internal static nint a1(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    var p = Ꮡ(@in, 0).Ꮡn;
    p.Value = 5;
    return @in[0].n;
}

internal static nint a2(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    var p = Ꮡ(@in, 0).at(packItem.Ꮡin, 1).Ꮡk;
    p.Value = 6;
    return @in[0].@in[1].k;
}

internal static nint a3(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    var p = Ꮡ(@in, 0).at(packItem.Ꮡin, 1);
    p.k = 7;
    return @in[0].@in[1].k;
}

internal static nint a4(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.sslice();

    var s = @in[0].@in[..];
    s[1].k = 8;
    return @in[0].@in[1].k;
}

internal static partial nint a5(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    var f = Ꮡ(@in, 0).inc;
    f();
    f();
    return @in[0].n;
}

internal static nint a6(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    var p = Ꮡ(@in, 0).of(packItem.Ꮡk);
    p.Value += 4;
    return @in[0].k;
}

internal static partial nint a7(params ꓸꓸꓸжpackItem @inʗp) {
    var @in = @inʗp.sslice();

    var p = @in[0].Ꮡn;
    p.Value += 5;
    @in[0].inc();
    var recvʗ1 = @in[0];
    var f = [GoWrapper("(*packItem).inc-fm")] () => recvʗ1.inc();
    f();
    return @in[0].n;
}
internal static nint a8(params variadic<array<nint>> @inʗp) {
    var @in = @inʗp.slice();

    var p = Ꮡ(@in, 0).at<nint>(1);
    p.Value = 5;
    var s = @in[1][..];
    s[0] = 6;
    return @in[0][1] * 10 + @in[1][0];
}

internal static ж<nint> a9(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.slice();

    return Ꮡ(@in, 0).Ꮡn;
}

internal static partial nint a10(params ꓸꓸꓸpackItem @inʗp) {
    var @in = @inʗp.sslice();

    [GoFunc("a10.func1")] nint f(params ꓸꓸꓸpackInner inΔ1ʗp) {
        var inΔ1 = inΔ1ʗp.slice();
        var p = Ꮡ(inΔ1, 0).Ꮡk;
        p.Value++;
        return inΔ1[0].k;
    }
    return f(@in[0].@in[0], @in[0].packInner);
}

internal static void elementFields() {
    var y = new slice<packItem>(1, () => new(nil));
    fmt.Println(a1(y.ꓸꓸꓸ), a2(y.ꓸꓸꓸ), a3(y.ꓸꓸꓸ), a4(y.ꓸꓸꓸ), a5(y.ꓸꓸꓸ), a6(y.ꓸꓸꓸ), a7(Ꮡ(y, 0)), a10(y.ꓸꓸꓸ), y[0].n, y[0].@in.Clone(), y[0].k);
    a9(y.ꓸꓸꓸ).Value = 77;
    var evalᴛ1 = a1(new packItem());
    var evalᴛ2 = a2(new packItem());
    var evalᴛ3 = a3(new packItem());
    var evalᴛ4 = a4(new packItem());
    var evalᴛ5 = a5(new packItem());
    var evalᴛ6 = a6(new packItem());
    var evalᴛ7 = a7(Ꮡ(new packItem()));
    var evalᴛ8 = a8(new nint[]{}.array(2), new nint[]{}.array(2));
    var evalᴛ9 = a9(new packItem(n: 4));
    var evalᴛ10 = a10(new packItem());
    fmt.Println(y[0].n, evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4, evalᴛ5, evalᴛ6, evalᴛ7, evalᴛ8, evalᴛ9.Value, evalᴛ10);
    var x = new slice<packItem>(2, () => new(nil));
    fmt.Println(g1(x.ꓸꓸꓸ), g2(x.ꓸꓸꓸ), g3(x.ꓸꓸꓸ), g4(x.ꓸꓸꓸ), g5(x.ꓸꓸꓸ), g6(x.ꓸꓸꓸ), g7(x.ꓸꓸꓸ), g8(x.ꓸꓸꓸ), g9(x.ꓸꓸꓸ));
    var evalᴛ11 = Ꮡ(x, 0).of(packItem.Ꮡat).Load();
    fmt.Println(x[0].n, x[1].n, x[0].@in.Clone(), x[0].k, evalᴛ11, x[0].b);
    fmt.Println(g1(new packItem()), g2(new packItem()), g3(new packItem()), g4(new packItem()), g5(new packItem()), g6(new packItem()), g7(new packItem()), g8(new packItem()), g9(new packItem(), new packItem()));
    var v = g10<packItem, packItemжg10_PΔshape>(new packItem(n: 2));
    fmt.Println(v.n, g11(new Δsync.Mutex()), g12(new atomic.Int64()), g13(new packText()));
}

} // end main_package
