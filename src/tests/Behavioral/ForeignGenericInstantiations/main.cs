namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using time = time_package;
using lib = ForeignGenericInstantiations.lib_package;
using ForeignGenericInstantiations;
using ꓸꓸꓸnexter = variadic<main_package.nexter>;

partial class main_package {

partial struct cache<K, V> {
    /*embed*/ public sync_package.Mutex Mutex;
    internal map<K, V> items;
}

partial struct definedG<V> /*cache<nint, V>*/;

// Go method set entry for 'definedG.Lock()', which cache promotes from an embedded field; definedG is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock<V>(this ж<definedG<V>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<definedG<V>, cache<nint, V>>().of(cache<nint, V>.ᏑMutex).Lock();

// Go method set entry for 'definedG.TryLock()', which cache promotes from an embedded field; definedG is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryLock<V>(this ж<definedG<V>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<definedG<V>, cache<nint, V>>().of(cache<nint, V>.ᏑMutex).TryLock();

// Go method set entry for 'definedG.Unlock()', which cache promotes from an embedded field; definedG is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock<V>(this ж<definedG<V>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<definedG<V>, cache<nint, V>>().of(cache<nint, V>.ᏑMutex).Unlock();

partial struct defined /*cache<nint, @string>*/;

// Go method set entry for 'defined.Lock()', which cache promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock(this ж<defined> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<defined, cache<nint, @string>>().of(cache<nint, @string>.ᏑMutex).Lock();

// Go method set entry for 'defined.TryLock()', which cache promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryLock(this ж<defined> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<defined, cache<nint, @string>>().of(cache<nint, @string>.ᏑMutex).TryLock();

// Go method set entry for 'defined.Unlock()', which cache promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock(this ж<defined> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<defined, cache<nint, @string>>().of(cache<nint, @string>.ᏑMutex).Unlock();

internal static partial void with<L>(L l, Action f)
    where L : Δsync.Locker
{
    l = l.ΔCopy();

    l.Lock();
    f();
    l.Unlock();
}

partial interface nexter {
    nint Next();
}

internal static partial void locked(Δsync.Locker l, Action f) { GoFrame ᒐ = default; try {
    l.Lock();
    defer(l.Unlock, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void next(params ꓸꓸꓸnexter nsʗp) {
    var ns = nsʗp.sslice();

    foreach (var (_, n) in range(ns)) {
        fmt.Print(n.Next(), n.Next(), " ");
    }
    fmt.Println();
}

internal static partial void main() {
    ref var a = ref heap(new lib.Guarded<@string, nint>(), out var Ꮡa);
    ref var b = ref heap(new lib.Guarded<@string, int64>(), out var Ꮡb);
    Δsync.Locker la = new lib_GuardedжLockerᴛ2(Ꮡa), lb = new lib_GuardedжLocker(Ꮡb);
    locked(la, [GoFunc("main.func1")] () => {
        Ꮡa.Value.Items = new map<@string, nint>{["a"] = 1};
    });
    locked(lb, [GoFunc("main.func2")] () => {
        Ꮡb.Value.Items = new map<@string, int64>{["b"] = 2};
    });
    fmt.Println(Ꮡa.of(lib.Guarded<@string, nint>.ᏑMutex).TryLock(), Ꮡb.of(lib.Guarded<@string, int64>.ᏑMutex).TryLock(), AreEqual(la, lb), len(a.Items), len(b.Items));
    Ꮡa.of(lib.Guarded<@string, nint>.ᏑMutex).Unlock();
    Ꮡb.of(lib.Guarded<@string, int64>.ᏑMutex).Unlock();

    fmt.Stringer s = new lib_StampᴠStringerᴛ2(new lib.Stamp<nint>(Duration: time.Second)), t = new lib_StampᴠStringer(new lib.Stamp<@string>(Duration: time.Minute));
    fmt.Println(s.String(), t.String(), AreEqual(s, t));
    var ps = Ꮡ(new lib.Stamp<nint>(Duration: time.Hour));
    (s, t) = (new lib_StampжStringerᴛ2(ps), new lib_StampжStringer(Ꮡ(new lib.Stamp<bool>(Duration: (time.Duration)(7200000000000L)))));
    fmt.Println(s, t);
    var (got, okΔ1) = s._<ж<lib.Stamp<nint>>>(ᐧ); if (okΔ1) {
        fmt.Println("same", got == ps);
    }
    var (_, ok) = t._<ж<lib.Stamp<nint>>>(ᐧ);
    fmt.Println("other", ok);

    next(new lib_Namedжnexterᴛ2(Ꮡ(new lib.Named<nint>())), new lib_Namedжnexter(Ꮡ(new lib.Named<@string>())), new lib_Ownжnexter<nint>(Ꮡ(new lib.Own<nint>())), new lib_Ownжnexter<@string>(Ꮡ(new lib.Own<@string>())));

    ref var d = ref heap(new definedG<nint>(), out var Ꮡd);
    Ꮡd.of(definedG<nint>.ᏑMutex).Lock();
    d.items = new map<nint, nint>{[1] = 2};
    Ꮡd.of(definedG<nint>.ᏑMutex).Unlock();
    locked(new definedGжLocker<nint>(Ꮡd), [GoFunc("main.func3")] () => {
        Ꮡd.Value.items[2] = 3;
    });
    ref var e = ref heap(new defined(), out var Ꮡe);
    Ꮡe.of(defined.ᏑMutex).Lock();
    Ꮡe.of(defined.ᏑMutex).Unlock();
    locked(new definedжLocker(Ꮡe), [GoFunc("main.func4")] () => {
        Ꮡe.Value.items = new map<nint, @string>{[1] = "x"};
    });
    fmt.Println("defined", len(d.items), len(e.items));

    var c = Ꮡ(new cache<@string, nint>());
    var cʗ1 = c;
    with<cacheжLockerᴾ<@string, nint>>(c, [GoFunc("main.func5")] () => {
        cʗ1.items = new map<@string, nint>{["c"] = 3};
    });
    with<GuardedжLockerᴾ<@string, nint>>(Ꮡa, [GoFunc("main.func6")] () => {
        Ꮡa.Value.Items["b"] = 4;
    });
    with<GuardedжLockerᴾ<@string, int64>>(Ꮡb, [GoFunc("main.func7")] () => {
        Ꮡb.Value.Items["b"] = 4;
    });
    with<definedGжLockerᴾ<nint>>(Ꮡd, [GoFunc("main.func8")] () => {
        Ꮡd.Value.items[3] = 4;
    });
    with<definedжLockerᴾ>(Ꮡe, [GoFunc("main.func9")] () => {
        Ꮡe.Value.items[2] = "y";
    });
    fmt.Println("with", c.items, a.Items, b.Items, d.items, e.items);

    definedTypes();
}

} // end main_package
