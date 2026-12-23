namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;

partial class main_package {

partial struct one<V> {
    internal Δsync.Mutex mu;
    internal V v;
}

partial struct two<V> {
    internal Δsync.Mutex mu;
    internal array<one<V>> m = new(2);
}

internal static ж<V> pin<V>(this ж<one<V>> Ꮡo, Action<ж<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    f(Ꮡo.Ꮡv);
    return Ꮡo.Ꮡv;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*[2]*/ array<ж<V>> pin<V>(this ж<two<V>> Ꮡt, Action<ж<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return array<ж<V>>([Ꮡ(t.m, 0).pin(f), Ꮡ(t.m, 1).pin(f)]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*[3]*/ array<nint> pad<V>(this ж<one<V>> Ꮡo, /*[3]*/ array<nint> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    return a.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*[4]*/ array<nint> pad<V>(this ж<two<V>> Ꮡt, /*[5]*/ array<nint> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return new array<nint>(a[1..], 4);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*<-*/channel<V> feed<V>(this ж<one<V>> Ꮡo, channel<V> c) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    c.ᐸꟷ(o.v.ΔCopy());
    return c.AsRecvOnly();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static channel/*<-*/<V> feed<V>(this ж<two<V>> Ꮡt, channel<V> c) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    c.ᐸꟷ(t.m[1].v.ΔCopy());
    return c.AsSendOnly();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*[1]*/ array<nint> join<V>(this ж<one<V>> Ꮡo, Func<V, nint> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    return array<nint>([f(o.v)]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*[2]*/ array<nint> join<V>(this ж<two<V>> Ꮡt, Func<V, nint> f, ж<one<V>> p) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return array<nint>([p.join(f)[0], Ꮡ(t.m, 1).join(f)[0]]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static (/*<-*/channel<V>, /*[6]*/ array<V>) mix<V>(this ref one<V> o, channel<V> c, /*[3]*/ array<V> a) {
    a = a.Clone();

    o.v = a[1].ΔCopy();
    return (c.AsRecvOnly(), array<V>(6, [o.v.ΔCopy()]));
}

internal static (channel/*<-*/<V>, /*[7]*/ array<V>) mix<V>(this ж<two<V>> Ꮡt, channel<V> c, /*[3]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return (c.AsSendOnly(), array<V>(7, [t.m[0].v.ΔCopy()]));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static (/*<-*/channel<V>, /*[8]*/ array<V>) raw<V>(this ref one<V> o, channel<V> c, /*[3]*/ array<V> a) {
    a = a.Clone();

    o.v = a[2].ΔCopy();
    return (c.AsRecvOnly(), array<V>(8, [o.v.ΔCopy()]));
}

internal static (channel/*<-*/<V>, /*[9]*/ array<V>) raw<V>(this ref two<V> t, channel<V> c, /*[2]*/ array<V> a) {
    a = a.Clone();

    t.m[1].v = a[0].ΔCopy();
    return (c.AsSendOnly(), array<V>(9, [t.m[1].v.ΔCopy()]));
}

internal static @string signature(any f) {
    var t = reflect.TypeOf(f);
    @string s = "";
    foreach (var i in range(t.NumIn())) {
        if (t.In(i).Kind() == reflect.Array) {
            s += fmt.Sprint(" in ", t.In(i).Len());
        }
    }
    foreach (var i in range(t.NumOut())) {
        switch (t.Out(i).Kind()) {
        case var ᴛ when ᴛ == reflect.Array: {
            s += fmt.Sprint(" out ", t.Out(i).Len());
            break;
        }
        case var ᴛ when ᴛ == reflect.Chan: {
            s += " "u8 + t.Out(i).ChanDir().String();
            break;
        }}

    }
    return s;
}

internal static void main() {
    ref var t = ref heap(new two<nint>(), out var Ꮡt);
    nint n = 0;
    var r = Ꮡt.pin([GoFunc("main.func1")] (ж<nint> p) => {
        n++;
        p.Value = n;
    });
    fmt.Println(r[0].Value, r[1].Value, len(r));
    fmt.Println(Ꮡt.at(two<nint>.Ꮡm, 0).pad(array<nint>([1, 2, 3])), Ꮡt.pad(array<nint>([1, 2, 3, 4, 5])));

    var c = new channel<nint>(2);
    fmt.Println(ᐸꟷ(Ꮡt.at(two<nint>.Ꮡm, 0).feed(c)));
    Ꮡt.feed(c);
    fmt.Println(ᐸꟷ(c));
    fmt.Println(Ꮡt.at(two<nint>.Ꮡm, 0).join([GoFunc("main.func2")] (nint v) => v * 10), Ꮡt.join([GoFunc("main.func3")] (nint v) => v * 10, Ꮡt.at(two<nint>.Ꮡm, 0)));

    var (_, m1) = t.m[0].mix(c, array<nint>([7, 8, 9]));
    var (_, m2) = Ꮡt.mix(c, array<nint>([7, 8, 9]));
    var (_, r1) = t.m[0].raw(c, array<nint>([7, 8, 9]));
    var (_, r2) = t.raw(c, array<nint>([7, 8]));
    fmt.Println(m1, m2, r1, r2);

    fmt.Println("What reflect reads of each:");
    fmt.Println("pin", signature(((Func<ж<one<nint>>, Action<ж<nint>>, ж<nint>>)(main_package.pin))), signature(((Func<ж<two<nint>>, Action<ж<nint>>, array<ж<nint>>>)(main_package.pin))));
    fmt.Println("pad", signature(((Func<ж<one<nint>>, array<nint>, array<nint>>)(main_package.pad))), signature(((Func<ж<two<nint>>, array<nint>, array<nint>>)(main_package.pad))));
    fmt.Println("feed", signature(((Func<ж<one<nint>>, channel<nint>, /*<-*/channel<nint>>)(main_package.feed))), signature(((Func<ж<two<nint>>, channel<nint>, channel/*<-*/<nint>>)(main_package.feed))));
    fmt.Println("join", signature(((Func<ж<one<nint>>, Func<nint, nint>, array<nint>>)(main_package.join))), signature(((Func<ж<two<nint>>, Func<nint, nint>, ж<one<nint>>, array<nint>>)(main_package.join))));
    fmt.Println("mix", signature(((Func<ж<one<nint>>, channel<nint>, array<nint>, (/*<-*/channel<nint>, array<nint>)>)(main_package.mix))), signature(((Func<ж<two<nint>>, channel<nint>, array<nint>, (channel/*<-*/<nint>, array<nint>)>)(main_package.mix))));
    fmt.Println("raw", signature(((Func<ж<one<nint>>, channel<nint>, array<nint>, (/*<-*/channel<nint>, array<nint>)>)(main_package.raw))), signature(((Func<ж<two<nint>>, channel<nint>, array<nint>, (channel/*<-*/<nint>, array<nint>)>)(main_package.raw))));
}

} // end main_package
