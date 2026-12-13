namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct Pointer /*global::go.unsafe_package.Pointer*/;

partial struct Pointer2 /*global::go.unsafe_package.Pointer*/;

partial struct atomicInfo {
    internal Pointer p;
}

partial struct holder {
    internal nint n;
    internal @unsafe.Pointer up;
}

internal partial struct main_mp /*dyn*/ {
    internal Pointer2 p;
}

internal static void main() {
    ref var x = ref heap<nint>(42, out var Ꮡx);
    Pointer p = (Pointer)@unsafe.Pointer.FromPinnedBox(Ꮡx);
    Pointer q = default;

    ref var mi = ref heap(new atomicInfo(), out var Ꮡmi);
    var pp = Ꮡmi.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>();
    fmt.Println("zero", mi.p == default, mi.p == q);
    atomic.StorePointer(pp, (@unsafe.Pointer)p);
    fmt.Println("set", mi.p == default, mi.p != default, mi.p == p);
    atomic.StorePointer(pp, nil);
    fmt.Println("store-nil", mi.p == default, mi.p != default, mi.p == q, q == mi.p, (@unsafe.Pointer)mi.p == nil);
    atomic.StorePointer(pp, (@unsafe.Pointer)p);
    @unsafe.Pointer old = atomic.SwapPointer(pp, nil);
    fmt.Println("swap-nil", mi.p == default, mi.p == q, ((Pointer)old) == p);
    fmt.Println("cas-nil", atomic.CompareAndSwapPointer(pp, nil, (@unsafe.Pointer)p), mi.p == p);
    atomic.StorePointer(pp, nil);
    var m = new map<Pointer, nint>{[q] = 1};
    var (v, ok) = m[mi.p, ꟷ];
    fmt.Println("map-key", v, ok, len(m));
    m[mi.p] = 2;
    fmt.Println("map-store", len(m), m[q]);
    any e = mi.p;
    any z = q;
    fmt.Println("iface", AreEqual(e, z));

    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    var rp = Ꮡup.Reinterpret<@unsafe.Pointer, Pointer>();
    rp.Value = p;
    fmt.Println("reverse-store", up == (@unsafe.Pointer)p);
    up = default;
    fmt.Println("reverse-read", rp.Value == default);
    ref var h = ref heap(new holder(), out var Ꮡh);
    var fp = Ꮡh.Ꮡup.Reinterpret<@unsafe.Pointer, Pointer>();
    fp.Value = p;
    fmt.Println("reverse-field", h.up == (@unsafe.Pointer)p, fp.Value == p);
    var ups = new slice<@unsafe.Pointer>(3);
    var ep = Ꮡ(ups, 1).Reinterpret<@unsafe.Pointer, Pointer>();
    ep.Value = p;
    fmt.Println("reverse-element", ups[1] == (@unsafe.Pointer)p, ups[0] == nil, ep.Value == p);
    var np = @new<@unsafe.Pointer>();
    (np.Reinterpret<@unsafe.Pointer, Pointer>()).Value = p;
    fmt.Println("reverse-new", @unsafe.Pointer.LoadWord(np) == (@unsafe.Pointer)p);
    var rt = rp.Reinterpret<Pointer, @unsafe.Pointer>();
    fmt.Println("round-trip", rt == Ꮡup);

    ref var mp = ref heap(new main_mp(), out var Ꮡmp);
    var pp2 = Ꮡmp.of(main_mp.Ꮡp).Reinterpret<Pointer2, @unsafe.Pointer>();
    atomic.StorePointer(pp2, (@unsafe.Pointer)p);
    atomic.StorePointer(pp2, nil);
    Pointer2 z2 = default;
    fmt.Println("defined2-nil", mp.p == default, mp.p == z2);
    var m2 = new map<Pointer2, nint>{[z2] = 1};
    var (_, ok2) = m2[mp.p, ꟷ];
    fmt.Println("defined2-map", ok2);
    ref var up2 = ref heap<@unsafe.Pointer>(out var Ꮡup2);
    var rp2 = Ꮡup2.Reinterpret<@unsafe.Pointer, Pointer2>();
    rp2.Value = (Pointer2)(@unsafe.Pointer)p;
    fmt.Println("defined2-reverse", up2 == (@unsafe.Pointer)p, rp2.Value == ((Pointer2)(@unsafe.Pointer)p));
}

} // end main_package
