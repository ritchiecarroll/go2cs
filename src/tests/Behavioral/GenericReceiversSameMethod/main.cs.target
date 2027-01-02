namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;
using lib = GenericReceiversSameMethod.lib_package;
using GenericReceiversSameMethod;

partial class main_package {

partial struct one<V> {
    internal Δsync.Mutex mu;
    internal V v;
}

partial struct two<V> {
    internal Δsync.Mutex mu;
    internal array<one<V>> m = new(2);
}

internal static partial ж<V> pin<V>(this ж<one<V>> Ꮡo, Action<ж<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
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

internal static partial void visit<V>(this ж<one<V>> Ꮡo, /*func([2])*/ Action<array<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    f(array<V>(2, [o.v.ΔCopy()]));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static partial void visit<V>(this ж<two<V>> Ꮡt, /*func([3])*/ Action<array<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    f(new array<V>(3){[1] = t.m[1].v.ΔCopy()});
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static /*[2]*/ array<V> both<V>(this ref one<V> o, V v) {
    v = v.ΔCopy();

    assign(ref o.v, v);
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

internal static V arrays<V>(this ж<one<V>> Ꮡo, /*[2]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    assign(ref o.v, a[1]);
    return a[0].ΔCopy();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static V arrays<V>(this ж<two<V>> Ꮡt, /*[3]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    assign(ref t.m[0].v, a[2]);
    return a[0].ΔCopy();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static V mixed<V>(this ref one<V> o, /*[2]*/ array<V> a) {
    a = a.Clone();

    assign(ref o.v, a[1]);
    return a[0].ΔCopy();
}

internal static V mixed<V>(this ж<two<V>> Ꮡt, /*[3]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    assign(ref t.m[0].v, a[2]);
    return a[0].ΔCopy();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static V byValue<V>(this three<V> o, /*[2]*/ array<V> a) {
    a = a.Clone();

    return a[1].ΔCopy();
}

internal static V byValue<V>(this ж<two<V>> Ꮡt, /*[3]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    assign(ref t.m[0].v, a[2]);
    return a[0].ΔCopy();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static V next<V>(this ж<one<V>> Ꮡo, /*<-*/channel<V> c) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    assign(ref o.v, ᐸꟷ(c));
    return o.v.ΔCopy();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static V next<V>(this ж<two<V>> Ꮡt, channel<V> c) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    assign(ref t.m[1].v, ᐸꟷ(c));
    return t.m[1].v.ΔCopy();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static nint peek<V>(this ref one<V> o, /*<-*/channel<V> c) { return len(c); }

internal static nint peek<V>(this ref two<V> t, channel<V> c) { return cap(c); }

partial struct One<V> {
    internal Δsync.Mutex mu;
    internal V v;
}

partial struct Two<V> {
    internal Δsync.Mutex mu;
    internal V v;
}

partial struct Three<V> {
    internal V v;
}

partial struct Plain {
    internal Δsync.Mutex mu;
    internal nint v;
}

public delegate void Fn<V>(V _);

public static /*[2]*/ array<V> Box<V>(this ж<One<V>> Ꮡo, /*<-*/channel<V> c, /*[2]*/ array<V> a, /*func([4])*/ Action<array<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    return a.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[3]*/ array<V> Box<V>(this ж<Two<V>> Ꮡt, channel<V> c, /*[3]*/ array<V> a, /*func([5])*/ Action<array<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return a.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[2]*/ array<V> Ref<V>(this ref One<V> o, /*<-*/channel<V> c, /*[2]*/ array<V> a, /*func([4])*/ Action<array<V>> f) {
    a = a.Clone();

    assign(ref o.v, a[0]);
    return a.Clone();
}

public static /*[3]*/ array<V> Ref<V>(this ref Two<V> t, channel/*<-*/<V> c, /*[3]*/ array<V> a, /*func([5])*/ Action<array<V>> f) {
    a = a.Clone();

    assign(ref t.v, a[0]);
    return a.Clone();
}

public static (/*<-*/channel<V>, /*[2]*/ array<V>) Mix<V>(this ref One<V> o, /*<-*/channel<V> c, /*[2]*/ array<V> a, /*func([4])*/ Action<array<V>> f) {
    a = a.Clone();

    assign(ref o.v, a[0]);
    return (c, a.Clone());
}

public static (channel<V>, /*[3]*/ array<V>) Mix<V>(this ж<Two<V>> Ꮡt, channel<V> c, /*[3]*/ array<V> a, /*func([5])*/ Action<array<V>> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return (c, a.Clone());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[2]*/ array<V> Val<V>(this Three<V> o, /*<-*/channel<V> c, /*[2]*/ array<V> a) {
    a = a.Clone();

    return a.Clone();
}

public static /*[3]*/ array<V> Val<V>(this ж<Two<V>> Ꮡt, channel/*<-*/<V> c, /*[3]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return a.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[2]*/ array<nint> Non(this ж<Plain> Ꮡp, /*<-*/channel<nint> c, /*[2]*/ array<nint> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var p = ref Ꮡp.DerefOrNull();

    p.mu.Lock();
    /* defer p.mu.Unlock() */ ᒐd1 = true;
    return a.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡp.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[3]*/ array<V> Non<V>(this ж<Two<V>> Ꮡt, channel/*<-*/<V> c, /*[3]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return a.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[2]*/ array<V> Fun<V>(this ж<Fn<V>> Ꮡf, /*<-*/channel<V> c, /*[2]*/ array<V> a) {
    a = a.Clone();

    return a.Clone();
}

public static /*[3]*/ array<V> Fun<V>(this ж<Two<V>> Ꮡt, channel/*<-*/<V> c, /*[3]*/ array<V> a) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    a = a.Clone();
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return a.Clone();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[2]*/ array<V> Far<V>(this ж<One<V>> Ꮡo, /*<-*/channel<V> c) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    o.mu.Lock();
    /* defer o.mu.Unlock() */ ᒐd1 = true;
    return new V[]{}.array(2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[3]*/ array<V> Far<V>(this ж<Two<V>> Ꮡt, channel<V> c, ж<One<V>> o) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var t = ref Ꮡt.DerefOrNull();

    t.mu.Lock();
    /* defer t.mu.Unlock() */ ᒐd1 = true;
    return new V[]{}.array(3);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡt.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

public static /*[6]*/ array<V> Own<V>(this ref One<V> o, /*[2]*/ array<V> a, /*func([4])*/ Action<array<V>> f) {
    a = a.Clone();

    assign(ref o.v, a[0]);
    return new V[]{}.array(6);
}

public static /*[9]*/ array<nint> Own(this ref Plain p, /*[7]*/ ж<array<nint>> Ꮡa, /*func([8])*/ Action<array<nint>> f) {
    ref var a = ref Ꮡa.DerefOrNull();

    p.v = a[0];
    return new nint[]{}.array(9);
}

internal static partial void methods(any v) {
    var t = reflect.TypeOf(v);
    fmt.Println(t);
    foreach (var i in range(t.NumMethod())) {
        fmt.Println("  ", t.Method(i).Name, t.Method(i).Type);
    }
}

internal static partial /*[5]*/ array<nint> plain(/*func([4])*/ Func<array<nint>, nint> f) { return array<nint>(5, [f(array<nint>([1, 2, 3, 4]))]); }

internal static partial void main() {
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
    fmt.Println(Ꮡt.at(two<nint>.Ꮡm, 0).arrays(array<nint>([11, 12])), Ꮡt.arrays(array<nint>([13, 14, 15])), t.m[0].v);
    fmt.Println(t.m[0].mixed(array<nint>([16, 17])), Ꮡt.mixed(array<nint>([18, 19, 20])), t.m[0].v);
    fmt.Println(new three<nint>().byValue(array<nint>([21, 22])), Ꮡt.byValue(array<nint>([23, 24, 25])), t.m[0].v);
    var c = new channel<nint>(3);
    c.ᐸꟷ(26);
    c.ᐸꟷ(27);
    c.ᐸꟷ(28);
    fmt.Println(Ꮡt.at(two<nint>.Ꮡm, 0).next(c.AsRecvOnly()), Ꮡt.next(c), t.m[0].peek(c.AsRecvOnly()), t.peek(c));
    fmt.Printf("%T %T\n"u8, ((Func<ж<two<nint>>, channel<nint>, nint>)(main_package.next)), ((Func<ж<two<nint>>, channel<nint>, nint>)(main_package.peek)));

    var p = reflect.TypeOf(plain);
    fmt.Println(plain([GoFunc("main.func4")] ([GoArrayDims(4)] array<nint> a) => {
        a = a.Clone();
        return len(a);
    }), p.In(0).In(0).Len(), p.Out(0).Len());
    fmt.Println(reflect.TypeOf(((Func<ж<two<nint>>, Action<ж<nint>>, array<ж<nint>>>)(main_package.pin))).NumOut(), reflect.TypeOf(((Func<ж<two<nint>>, nint, array<nint>>)(main_package.both))).Out(0).Kind());

    methods(@new<One<nint>>());
    methods(@new<Two<@string>>());
    methods(new Three<nint>());
    methods(@new<Three<nint>>());
    methods(@new<Plain>());
    methods(@new<Fn<nint>>());
    var (box, _) = reflect.TypeOf(@new<Two<nint>>()).MethodByName("Box");
    fmt.Println(box.Type.In(1).ChanDir(), box.Type.In(2).Len(), box.Type.In(3).In(0).Len(), box.Type.Out(0).Len());
    var (next, _) = reflect.TypeOf(@new<One<nint>>()).MethodByName("Ref");
    fmt.Println(next.Type.In(1).ChanDir(), next.Type.In(2).Len(), next.Type.In(3).In(0).Len(), next.Type.Out(0).Len());
    fmt.Println(reflect.TypeOf(((Func<ж<Two<nint>>, channel<nint>, array<nint>, Action<array<nint>>, array<nint>>)(main_package.Box))), reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<ж<One<nint>>, /*<-*/channel<nint>, array<nint>, Action<array<nint>>, array<nint>>>(((Func<ж<One<nint>>, /*<-*/channel<nint>, array<nint>, Action<array<nint>>, array<nint>>)(main_package.Ref)), typeof(Func<ж<One<nint>>, global::go.golib.RecvChanᴅ<nint>, array<nint>, Action<array<nint>>, array<nint>>))));
    var r2 = box.Func.Call(new reflect.Value[]{reflect.ValueOf(@new<Two<nint>>()), reflect.ValueOf(c), reflect.ValueOf(array<nint>([29, 30, 31])), reflect.ValueOf([GoFunc("main.func5")] ([GoArrayDims(5)] array<nint> _Δp0) => {
    })}.slice());
    fmt.Println(r2[0]);

    foreach (var (_, s) in range(slice<lib.Set<@string>>([lib.Safe<@string>((@string)"a", (@string)"b"), lib.Unsafe<@string>((@string)"c")]))) {
        foreach (var v in s.Iter()) {
            fmt.Print(v, " ");
        }

        fmt.Println(s.Pair(array<@string>(["x", "y"])));
        methods(s);
    }

    foreach (var (_, f) in range(lib.Exprs<nint>())) {
        fmt.Println(reflect.TypeOf(f));
    }
}

} // end main_package
