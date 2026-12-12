namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct Pointer /*global::go.unsafe_package.Pointer*/;

partial struct atomicInfo {
    internal Pointer p;
}

internal static Pointer Get(this ж<atomicInfo> Ꮡmi) {
    ref var mi = ref Ꮡmi.DerefOrNull();

    return (Pointer)atomic.LoadPointer(Ꮡ(mi.p));
}

internal static Pointer SetIfNil(this ж<atomicInfo> Ꮡmi, Pointer p) {
    ref var mi = ref Ꮡmi.DerefOrNull();

    if (atomic.CompareAndSwapPointer(Ꮡ(mi.p), nil, (@unsafe.Pointer)p)) {
        return p;
    }
    return Ꮡmi.Get();
}

internal static void main() {
    ref var mi = ref heap(new atomicInfo(), out var Ꮡmi);
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 42;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 7;
    Pointer p = (Pointer)@unsafe.Pointer.FromPinnedBox(Ꮡx);
    Pointer q = (Pointer)@unsafe.Pointer.FromPinnedBox(Ꮡy);
    fmt.Println("cas", Ꮡmi.Get() == default, Ꮡmi.SetIfNil(p) == p, Ꮡmi.Get() == p, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)Ꮡmi.Get()));
    fmt.Println("cas2", Ꮡmi.SetIfNil(q) == p, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)Ꮡmi.Get()));

    var pp = Ꮡ(mi.p);
    mi.p = q;
    fmt.Println("read-through", @unsafe.Pointer.LoadWord(pp) == (@unsafe.Pointer)q);
    @unsafe.Pointer.StoreWord(pp, (@unsafe.Pointer)p);
    fmt.Println("write-through", mi.p == p);
    atomic.StorePointer(pp, (@unsafe.Pointer)q);
    fmt.Println("store", mi.p == q, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)mi.p));

    ref var mj = ref heap(new atomicInfo(), out var Ꮡmj);
    setVia(Ꮡmj.Ꮡp, q);
    fmt.Println("param", mj.p == q);

    ref var local = ref heap<Pointer>(out var Ꮡlocal);
    var lp = Ꮡlocal;
    atomic.StorePointer(Ꮡ(~lp), (@unsafe.Pointer)p);
    fmt.Println("local", local == p);
    var s = new slice<Pointer>(2);
    atomic.StorePointer(Ꮡ(s[1]), (@unsafe.Pointer)q);
    fmt.Println("element", s[0] == default, s[1] == q);
    var np = @new<Pointer>();
    atomic.StorePointer(Ꮡ(~np), (@unsafe.Pointer)p);
    fmt.Println("new", np.Value == p);
}

internal static void setVia(ж<Pointer> slot, Pointer v) {
    atomic.StorePointer(Ꮡ(~slot), (@unsafe.Pointer)v);
}

} // end main_package
