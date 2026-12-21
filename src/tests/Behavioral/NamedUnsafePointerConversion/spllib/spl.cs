namespace go.go.namedunsafeptr;

using bytes = bytes_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class spl_package {

partial struct Ptr /*global::go.unsafe_package.Pointer*/;

internal static array<Ptr> kept = new(2);

public partial struct secret {
    internal nint v;
}

partial struct P /*ж<secret>*/;

public static P NewP(nint v) { return Ꮡ(new secret(v: v)); }

public static nint GetP(P p) { return p.v; }

partial struct R /*ж<bytes.Buffer>*/;

public static R NewR(@string s) { return bytes.NewBufferString(s); }

public static nint LenR(R r) { return ((ж<bytes.Buffer>)(r)).Len(); }

public static nint ReadInt(Ptr p, nint add) {
    return ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)p) + add;
}

public static void Keep(nint slot, Ptr p) { kept[slot] = p; }

public static nint ReadKept(nint slot) { return ReadInt(kept[slot], 0); }

public static void LoadPtr(Ptr ptr, Ptr dst) {
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)dst), atomic.LoadPointer(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)ptr)));
}

public static void InitPtr(Ptr ptr, Ptr dst) {
    if (!atomic.CompareAndSwapPointer(@unsafe.Pointer.To<@unsafe.Pointer>(ptr), (@unsafe.Pointer)default, @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(dst)))) {
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)dst), atomic.LoadPointer(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)ptr)));
    }
}

} // end spl_package
