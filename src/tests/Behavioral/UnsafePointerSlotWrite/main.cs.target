namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct node {
    internal nint id;
    internal ж<nint> next;
}

internal static void storeP(ж<ж<nint>> p, ж<nint> v) {
    atomic.StorePointer(p, v);
}

internal static ж<nint> loadP(ж<ж<nint>> p) {
    return @unsafe.Pointer.To<nint>(atomic.LoadPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~p))));
}

internal static ж<nint> swapP(ж<ж<nint>> p, ж<nint> v) {
    return @unsafe.Pointer.To<nint>(atomic.SwapPointer(p, v));
}

internal static bool casP(ж<ж<nint>> p, ж<nint> old, ж<nint> v) {
    return atomic.CompareAndSwapPointer(p, old, v);
}

internal static bool casNilP(ж<ж<nint>> p, ж<nint> v) {
    return atomic.CompareAndSwapPointer(p, default, v);
}

internal static void plainP(ж<ж<nint>> p, ж<nint> v) {
    p.ValueSlot = v;
}

internal static void plainNilP(ж<ж<nint>> p) {
    p.ValueSlot = default;
}

internal static void storeNilP(ж<ж<nint>> p) {
    atomic.StorePointer(p, default);
}

internal static ж<nint> /*ip*/ deferStore(ж<nint> v) { heap<ж<nint>>(out var Ꮡip); GoFrame ᒐ = default; try {
    ref var ip = ref Ꮡip.ValueSlot;

    defer((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), Ꮡip, v, ref ᒐ);
    ip = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡip.ValueSlot; }

internal static ж<nint> /*ip*/ deferSwap(ж<nint> v) { heap<ж<nint>>(out var Ꮡip); GoFrame ᒐ = default; try {
    ref var ip = ref Ꮡip.ValueSlot;

    defer((ᴛ1, ᴛ2) => atomic.SwapPointer(ᴛ1, ᴛ2), Ꮡip, v, ref ᒐ);
    ip = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡip.ValueSlot; }

internal static ж<nint> /*ip*/ deferCAS(ж<nint> v) { heap<ж<nint>>(out var Ꮡip); GoFrame ᒐ = default; try {
    ref var ip = ref Ꮡip.ValueSlot;

    defer((ᴛ1, ᴛ2, ᴛ3) => atomic.CompareAndSwapPointer(ᴛ1, ᴛ2, ᴛ3), Ꮡip, default(ж<nint>), v, ref ᒐ);
    ip = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡip.ValueSlot; }

internal static void deferStoreP(ж<ж<nint>> p, ж<nint> v) { GoFrame ᒐ = default; try {
    defer((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), p, v, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferStoreField(ж<node> n, ж<nint> v) { GoFrame ᒐ = default; try {
    defer((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), n.Ꮡnext, v, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<nint> /*ip*/ deferStoreEager(ж<nint> Ꮡv, ж<nint> later) { heap<ж<nint>>(out var Ꮡip); GoFrame ᒐ = default; try {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var ip = ref Ꮡip.ValueSlot;

    defer((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), Ꮡip, Ꮡv, ref ᒐ);
    Ꮡv = later; v = ref Ꮡv.DerefOrNull();
    ip = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡip.ValueSlot; }

internal static ж<nint> waitFor(ж<ж<nint>> p) {
    for (;;) {
        var got = @unsafe.Pointer.To<nint>(atomic.LoadPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~p)))); if (got != nil) {
            return got;
        }

        runtime.Gosched();
    }
}

internal static partial void goStoreP(ж<ж<nint>> p, ж<nint> v) {
    goǃ((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), p, v);
}

internal static partial void goCASP(ж<ж<nint>> p, ж<nint> v) {
    goǃ((ᴛ1, ᴛ2, ᴛ3) => atomic.CompareAndSwapPointer(ᴛ1, ᴛ2, ᴛ3), p, default(ж<nint>), v);
}

internal static ж<nint> forPost(ж<nint> v) {
    ref var ip = ref heap<ж<nint>>(out var Ꮡip);

    for (nint i = 0; i < 1; Ꮡip.ValueSlot = v) {
        i++;
    }

    return ip;
}

internal static void forPostP(ж<ж<nint>> p, ж<nint> v) {
    for (nint i = 0; i < 1; p.ValueSlot = v) {
        i++;
    }
}

internal static void main() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 2;

    var n = Ꮡ(new node(id: 1));
    atomic.StorePointer(n.Ꮡnext, Ꮡx);
    fmt.Println("field StorePointer:", n.next == Ꮡx);
    fmt.Println("field LoadPointer:", @unsafe.Pointer.To<nint>(atomic.LoadPointer(n.Ꮡnext)) == Ꮡx);
    var old = @unsafe.Pointer.To<nint>(atomic.SwapPointer(n.Ꮡnext, Ꮡy));
    fmt.Println("field SwapPointer:", old == Ꮡx, n.next == Ꮡy);
    var ok = atomic.CompareAndSwapPointer(n.Ꮡnext, Ꮡy, Ꮡx);
    fmt.Println("field CompareAndSwapPointer:", ok, n.next == Ꮡx);
    ok = atomic.CompareAndSwapPointer(n.Ꮡnext, Ꮡy, Ꮡy);
    fmt.Println("field CompareAndSwapPointer, stale old:", ok, n.next == Ꮡx);
    n.Ꮡnext.ValueSlot = Ꮡy;
    fmt.Println("field plain store:", n.next == Ꮡy);
    n.Ꮡnext.ValueSlot = default;
    fmt.Println("field plain store nil:", n.next == nil);

    var m = Ꮡ(new node(id: 2));
    storeP(m.Ꮡnext, Ꮡx);
    fmt.Println("param StorePointer:", m.next == Ꮡx);
    var loaded = Ꮡ(new node(id: 3, next: Ꮡx));
    fmt.Println("param LoadPointer:", loadP(loaded.Ꮡnext) == Ꮡx);
    old = swapP(m.Ꮡnext, Ꮡy);
    fmt.Println("param SwapPointer:", old == Ꮡx, m.next == Ꮡy);
    fmt.Println("param CompareAndSwapPointer:", casP(m.Ꮡnext, Ꮡy, Ꮡx), m.next == Ꮡx);
    fmt.Println("param CompareAndSwapPointer, stale old:", casP(m.Ꮡnext, Ꮡy, Ꮡy), m.next == Ꮡx);
    plainP(m.Ꮡnext, Ꮡy);
    fmt.Println("param plain store:", m.next == Ꮡy);
    m.next = default;
    fmt.Println("param CompareAndSwapPointer from nil:", casNilP(m.Ꮡnext, Ꮡx), m.next == Ꮡx);
    fmt.Println("param CompareAndSwapPointer from nil, taken:", casNilP(m.Ꮡnext, Ꮡy), m.next == Ꮡx);

    ref var ip = ref heap<ж<nint>>(out var Ꮡip);
    Ꮡip.ValueSlot = Ꮡx;
    fmt.Println("local plain store:", ip == Ꮡx);

    ref var lp = ref heap<ж<nint>>(out var Ꮡlp);
    fmt.Println("local LoadPointer nil:", atomic.LoadPointer(Ꮡlp) == nil);
    atomic.StorePointer(Ꮡlp, Ꮡx);
    fmt.Println("local StorePointer:", lp == Ꮡx);
    ref var sp = ref heap<ж<nint>>(out var Ꮡsp);
    fmt.Println("local SwapPointer from nil:", swapP(Ꮡsp, Ꮡy) == nil, sp == Ꮡy);
    ref var cp = ref heap<ж<nint>>(out var Ꮡcp);
    fmt.Println("local CompareAndSwapPointer from nil:", casNilP(Ꮡcp, Ꮡx), cp == Ꮡx);
    ref var pp = ref heap<ж<nint>>(out var Ꮡpp);
    storeP(Ꮡpp, Ꮡy);
    fmt.Println("local StorePointer through a parameter:", pp == Ꮡy, loadP(Ꮡpp) == Ꮡy);

    ref var np = ref heap<ж<nint>>(Ꮡx, out var Ꮡnp);
    plainNilP(Ꮡnp);
    fmt.Println("param plain store unsafe.Pointer(nil):", np == nil);
    np = Ꮡx;
    storeNilP(Ꮡnp);
    fmt.Println("param StorePointer unsafe.Pointer(nil):", np == nil);

    fmt.Println("defer StorePointer:", deferStore(Ꮡx) == Ꮡx);
    fmt.Println("defer SwapPointer:", deferSwap(Ꮡy) == Ꮡy);
    fmt.Println("defer CompareAndSwapPointer:", deferCAS(Ꮡx) == Ꮡx);
    ref var dp = ref heap<ж<nint>>(out var Ꮡdp);
    deferStoreP(Ꮡdp, Ꮡy);
    fmt.Println("defer StorePointer through a parameter:", dp == Ꮡy);
    var dn = Ꮡ(new node(id: 4));
    deferStoreField(dn, Ꮡx);
    fmt.Println("defer StorePointer, field:", dn.next == Ꮡx);
    fmt.Println("defer StorePointer, value evaluated at the statement:", deferStoreEager(Ꮡx, Ꮡy) == Ꮡx);
    ref var gp = ref heap<ж<nint>>(out var Ꮡgp);
    goStoreP(Ꮡgp, Ꮡx);
    fmt.Println("go StorePointer:", waitFor(Ꮡgp) == Ꮡx);
    ref var gc = ref heap<ж<nint>>(out var Ꮡgc);
    goCASP(Ꮡgc, Ꮡy);
    fmt.Println("go CompareAndSwapPointer:", waitFor(Ꮡgc) == Ꮡy);
    fmt.Println("for post plain store:", forPost(Ꮡx) == Ꮡx);
    ref var fp = ref heap<ж<nint>>(out var Ꮡfp);
    forPostP(Ꮡfp, Ꮡy);
    fmt.Println("for post plain store through a parameter:", fp == Ꮡy);

    ref var arr = ref heap(new array<nint>(3), out var Ꮡarr);
    ref var ep = ref heap<ж<nint>>(out var Ꮡep);
    storeP(Ꮡep, Ꮡarr.at<nint>(1));
    fmt.Println("CompareAndSwapPointer, one address spelled twice:", casP(Ꮡep, Ꮡarr.at<nint>(1), Ꮡarr.at<nint>(2)), ep == Ꮡarr.at<nint>(2));
    fmt.Println("CompareAndSwapPointer, another address:", casP(Ꮡep, Ꮡarr.at<nint>(1), Ꮡarr.at<nint>(0)), ep == Ꮡarr.at<nint>(2));
}

} // end main_package
