namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct node {
    internal nint id;
    internal ж<nint> next;
}

internal static void storeP(ж<ж<nint>> p, ж<nint> v) {
    atomic.StorePointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~p)), @unsafe.Pointer.FromPinnedBox(v));
}

internal static ж<nint> loadP(ж<ж<nint>> p) {
    return @unsafe.Pointer.To<nint>(atomic.LoadPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~p))));
}

internal static ж<nint> swapP(ж<ж<nint>> p, ж<nint> v) {
    return @unsafe.Pointer.To<nint>(atomic.SwapPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~p)), @unsafe.Pointer.FromPinnedBox(v)));
}

internal static bool casP(ж<ж<nint>> p, ж<nint> old, ж<nint> v) {
    return atomic.CompareAndSwapPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~p)), @unsafe.Pointer.FromPinnedBox(old), @unsafe.Pointer.FromPinnedBox(v));
}

internal static bool casNilP(ж<ж<nint>> p, ж<nint> v) {
    return atomic.CompareAndSwapPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(~p)), nil, @unsafe.Pointer.FromPinnedBox(v));
}

internal static void plainP(ж<ж<nint>> p, ж<nint> v) {
    (Ꮡ(@unsafe.Pointer.FromPinnedBox(~p))).Value = @unsafe.Pointer.FromPinnedBox(v);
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
    var old = @unsafe.Pointer.To<nint>(atomic.SwapPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(n.next)), @unsafe.Pointer.FromPinnedBox(Ꮡy)));
    fmt.Println("field SwapPointer:", old == Ꮡx, n.next == Ꮡy);
    var ok = atomic.CompareAndSwapPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(n.next)), @unsafe.Pointer.FromPinnedBox(Ꮡy), @unsafe.Pointer.FromPinnedBox(Ꮡx));
    fmt.Println("field CompareAndSwapPointer:", ok, n.next == Ꮡx);
    ok = atomic.CompareAndSwapPointer(Ꮡ(@unsafe.Pointer.FromPinnedBox(n.next)), @unsafe.Pointer.FromPinnedBox(Ꮡy), @unsafe.Pointer.FromPinnedBox(Ꮡy));
    fmt.Println("field CompareAndSwapPointer, stale old:", ok, n.next == Ꮡx);
    (Ꮡ(@unsafe.Pointer.FromPinnedBox(n.next))).Value = @unsafe.Pointer.FromPinnedBox(Ꮡy);
    fmt.Println("field plain store:", n.next == Ꮡy);
    (Ꮡ(@unsafe.Pointer.FromPinnedBox(n.next))).Value = default;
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
    (Ꮡ(@unsafe.Pointer.FromPinnedBox(ip))).Value = @unsafe.Pointer.FromPinnedBox(Ꮡx);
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
}

} // end main_package
