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

internal static void visit<V>(this ж<one<V>> Ꮡo, /*func([2])*/ Action<array<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    f(array<V>(2, [o.v.ΔCopy()]));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static void visit<V>(this ж<two<V>> Ꮡt, /*func([3])*/ Action<array<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    f(new array<V>(3){[1] = t.m[1].v.ΔCopy()});
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*[2]*/ array<V> both<V>(this ref one<V> o, V v) {
    v = v.ΔCopy();

    o.v = v.ΔCopy();
    return array<V>([o.v.ΔCopy(), v.ΔCopy()]);
}

internal static /*[3]*/ array<V> both<V>(this ж<two<V>> Ꮡt, V v) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    v = v.ΔCopy();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return array<V>([t.m[0].v.ΔCopy(), t.m[1].v.ΔCopy(), v.ΔCopy()]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

partial struct three<V> {
    internal V v;
}

internal static /*[2]*/ array<V> value<V>(this three<V> o, V v) { return array<V>([o.v.ΔCopy(), v.ΔCopy()]); }

internal static /*[3]*/ array<V> value<V>(this ж<two<V>> Ꮡt, V v) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    v = v.ΔCopy();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return array<V>([t.m[0].v.ΔCopy(), t.m[1].v.ΔCopy(), v.ΔCopy()]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static partial /*[5]*/ array<nint> plain(/*func([4])*/ Func<array<nint>, nint> f) { return array<nint>(5, [f(array<nint>([1, 2, 3, 4]))]); }

internal static void main() {
    ref var t = ref heap(new two<nint>(), out var Ꮡt);
    nint n = 0;
    var r = Ꮡt.pin([GoFunc("main.func1")] (ж<nint> pΔ1) => {
        n++;
        pΔ1.Value = n;
    });
    fmt.Println(r[0].Value, r[1].Value, len(r));
    Ꮡt.at(two<nint>.Ꮡm, 0).visit([GoFunc("main.func2")] ([GoArrayDims(2)] array<nint> a) => {
        a = a.Clone();
        fmt.Println(a);
    });
    Ꮡt.visit([GoFunc("main.func3")] ([GoArrayDims(3)] array<nint> a) => {
        a = a.Clone();
        fmt.Println(a);
    });
    fmt.Println(t.m[0].both(7), Ꮡt.both(8));
    fmt.Println(new three<nint>(8).value(9), Ꮡt.value(10));

    var p = reflect.TypeOf(plain);
    fmt.Println(plain([GoFunc("main.func4")] ([GoArrayDims(4)] array<nint> a) => {
        a = a.Clone();
        return len(a);
    }), p.In(0).In(0).Len(), p.Out(0).Len());
    fmt.Println(reflect.TypeOf(((Func<ж<two<nint>>, Action<ж<nint>>, array<ж<nint>>>)(main_package.pin))).NumOut(), reflect.TypeOf(((Func<ж<two<nint>>, nint, array<nint>>)(main_package.both))).Out(0).Kind());
}

} // end main_package
