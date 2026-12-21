namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

partial interface Value<T> {
    (T value, @string etag, error err) Get();
}

partial interface Replaceable<T> :
    Value<T>
{
    void Store(Value<T> _);
}

partial struct bytesValue {
    internal slice<byte> b;
    internal @string etag;
}

internal static (slice<byte>, @string, error) Get(this bytesValue v) { return (v.b, v.etag, default); }

partial struct Atomic<T> {
    internal atomic.Pointer<Value<T>> value;
}

internal static Replaceable<slice<byte>> _ᴛ1ʗ = new AtomicжReplaceable<slice<byte>>(Ꮡ(new Atomic<slice<byte>>()));

public static void Store<T>(this ж<Atomic<T>> Ꮡx, Value<T> valʗp) {
    ref var val = ref heap(valʗp, out var Ꮡval);

    Ꮡx.Ꮡvalue.Store(Ꮡval);
}

public static partial (T, @string, error) Get<T>(this ж<Atomic<T>> Ꮡx) { return (Ꮡx.Ꮡvalue.Load().ValueSlot).Get(); }

partial struct LastSuccess<T> {
    /*embed*/ public Atomic<T> Atomic;
    internal nint gets;
}

internal static Replaceable<slice<byte>> _ᴛ2ʗ = new LastSuccessжReplaceable<slice<byte>>(Ꮡ(new LastSuccess<slice<byte>>()));

public static (T, @string, error) Get<T>(this ж<LastSuccess<T>> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.gets++;
    return Ꮡc.ᏑAtomic.Get();
}

partial struct pinned {
    /*embed*/ public Atomic<slice<byte>> Atomic;
    internal @string note;
}

internal static Replaceable<slice<byte>> _ᴛ3ʗ = new pinnedжReplaceable(Ꮡ(new pinned()));

internal static partial void show(@string name, Replaceable<slice<byte>> r) {
    r.Store(new bytesValue(b: slice<byte>(name), etag: "e-"u8 + name));
    var (v, e, err) = r.Get();
    fmt.Println(name, (@string)v, e, err);
}

internal static void main() {
    var a = Ꮡ(new Atomic<slice<byte>>());
    show("atomic", new AtomicжReplaceable<slice<byte>>(a));

    var l = Ꮡ(new LastSuccess<slice<byte>>());
    show("last", new LastSuccessжReplaceable<slice<byte>>(l));
    show("again", new LastSuccessжReplaceable<slice<byte>>(l));
    fmt.Println("gets:", l.gets);

    var p = Ꮡ(new pinned(note: "closed"));
    show("pinned", new pinnedжReplaceable(p));
    fmt.Println("note:", p.note);

    Replaceable<slice<byte>> r1 = new AtomicжReplaceable<slice<byte>>(a), r2 = new AtomicжReplaceable<slice<byte>>(a);
    Replaceable<slice<byte>> r3 = new AtomicжReplaceable<slice<byte>>(Ꮡ(new Atomic<slice<byte>>()));
    fmt.Println("same pointer equal:", AreEqual(r1, r2), "different pointer equal:", AreEqual(r1, r3));

    var (_, isAtomic) = r1._<ж<Atomic<slice<byte>>>>(ᐧ);
    var (_, isLast) = r1._<ж<LastSuccess<slice<byte>>>>(ᐧ);
    fmt.Println("asserts:", isAtomic, isLast);
}

} // end main_package
