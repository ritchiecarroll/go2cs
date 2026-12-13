global using UP = go.unsafe_package.Pointer;

namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct Pointer /*global::go.unsafe_package.Pointer*/;

partial struct Pointer2 /*global::go.unsafe_package.Pointer*/;

partial struct Pointer3 /*global::go.unsafe_package.Pointer*/;

partial struct ViaAlias /*global::go.unsafe_package.Pointer*/;

partial struct atomicInfo {
    internal Pointer p;
}

internal static Pointer Get(this ж<atomicInfo> Ꮡmi) {
    return (Pointer)atomic.LoadPointer(Ꮡmi.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>());
}

internal static Pointer SetIfNil(this ж<atomicInfo> Ꮡmi, Pointer p) {
    if (atomic.CompareAndSwapPointer(Ꮡmi.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>(), nil, (@unsafe.Pointer)p)) {
        return p;
    }
    return Ꮡmi.Get();
}

internal partial struct main_mp /*dyn*/ {
    internal Pointer2 p;
}

internal partial struct main_m3 /*dyn*/ {
    internal Pointer3 p;
}

internal partial struct main_mv /*dyn*/ {
    internal ViaAlias p;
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

    var pp = Ꮡmi.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>();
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
    atomic.StorePointer(lp.Reinterpret<Pointer, @unsafe.Pointer>(), (@unsafe.Pointer)p);
    fmt.Println("local", local == p);
    var s = new slice<Pointer>(2);
    atomic.StorePointer(Ꮡ(s, 1).Reinterpret<Pointer, @unsafe.Pointer>(), (@unsafe.Pointer)q);
    fmt.Println("element", s[0] == default, s[1] == q);
    var np = @new<Pointer>();
    atomic.StorePointer(np.Reinterpret<Pointer, @unsafe.Pointer>(), (@unsafe.Pointer)p);
    fmt.Println("new", np.Value == p);

    ref var mk = ref heap(new atomicInfo(), out var Ꮡmk);
    atomic.StorePointer(Ꮡmk.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>(), (@unsafe.Pointer)p);
    fmt.Println("indirect", mk.p == p);
    ref var mp = ref heap(new main_mp(), out var Ꮡmp);
    atomic.StorePointer(Ꮡmp.of(main_mp.Ꮡp).Reinterpret<Pointer2, @unsafe.Pointer>(), (@unsafe.Pointer)q);
    fmt.Println("defined2", mp.p == ((Pointer2)(@unsafe.Pointer)q), ((Pointer)(@unsafe.Pointer)mp.p) == q, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)mp.p));
    ref var m3 = ref heap(new main_m3(), out var Ꮡm3);
    atomic.StorePointer(Ꮡm3.of(main_m3.Ꮡp).Reinterpret<Pointer3, @unsafe.Pointer>(), (@unsafe.Pointer)p);
    fmt.Println("defined3", m3.p == ((Pointer3)(@unsafe.Pointer)p), ((Pointer)(@unsafe.Pointer)m3.p) == p, ((Pointer2)(@unsafe.Pointer)m3.p) == ((Pointer2)(@unsafe.Pointer)p), ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)m3.p));
    ref var mv = ref heap(new main_mv(), out var Ꮡmv);
    fmt.Println("via-alias nil", mv.p == default);
    atomic.StorePointer(Ꮡmv.of(main_mv.Ꮡp).Reinterpret<ViaAlias, @unsafe.Pointer>(), (@unsafe.Pointer)q);
    fmt.Println("via-alias", mv.p == ((ViaAlias)(@unsafe.Pointer)q), ((Pointer)(@unsafe.Pointer)mv.p) == q, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)mv.p));
}

internal static void setVia(ж<Pointer> slot, Pointer v) {
    atomic.StorePointer(slot.Reinterpret<Pointer, @unsafe.Pointer>(), (@unsafe.Pointer)v);
}

} // end main_package
