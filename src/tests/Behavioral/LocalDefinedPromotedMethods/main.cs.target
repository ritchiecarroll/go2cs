namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;
using lib = LocalDefinedPromotedMethods.lib_package;
using LocalDefinedPromotedMethods;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct inner {
    internal nint v;
}

internal static void Set(this ref inner i, nint v) { i.v = v; }
internal static nint Get(this inner i) { return i.v; }
internal static @string String(this inner i) { return fmt.Sprint("inner ", i.v); }

partial struct @base {
    /*embed*/ internal inner inner;
}

internal static void Own(this ref @base b) { }

partial struct deep {
    internal nint n;
    /*embed*/ internal @base @base;
}
partial struct withPtr {
    /*embed*/ internal ж<inner> inner;
}
partial struct withIface {
    /*embed*/ public fmt_package.Stringer Stringer;
}
partial interface setter {
    void Set(nint _);
}
partial interface getter {
    nint Get();
}

internal static partial void apply(Action<nint> f, nint v) { f(v); }

internal partial struct values_local /*@base*/;

// Go method set entry for 'local.Get()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this values_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<values_local, @base>(ref recvᴛ).inner.Get();

// Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref values_local recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<values_local, @base>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'local.String()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this values_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<values_local, @base>(ref recvᴛ).inner.String();

internal static partial void values() { GoFrame ᒐ = default; try {
    ref var l = ref heap(new values_local(), out var Ꮡl);
    var f = Ꮡl.Set;
    f(4);
    var lʗ2 = l;
    var recvʗ1 = l;
    
    var lʗ1 = l;
    var g = [GoWrapper("inner.Get-fm")] () => recvʗ1.Get();
    var recvʗ2 = (Ꮡl).of(values_local.Ꮡinner);
    var h = [GoWrapper("(*inner).Set-fm")] (nint p1) => recvʗ2.Set(p1);
    var evalᴛ1 = g();
    fmt.Println(l.v, evalᴛ1);
    h(5);
    fmt.Println(l.Get(), g());
    apply(Ꮡl.Set, 6);
    var p = Ꮡl;
    var recvʗ3 = p.of(values_local.Ꮡinner);
    
    var pʗ1 = p;
    var k = [GoWrapper("(*inner).Set-fm")] (nint p1) => recvʗ3.Set(p1);
    k(7);
    var recvʗ4 = p.Value.inner;
    var m = [GoWrapper("inner.Get-fm")] () => recvʗ4.Get();
    var evalᴛ2 = m();
    fmt.Println(l.v, evalᴛ2);
    
    var e = ((Action<ж<values_local>, nint>)(main_package.Set));
    e(Ꮡl, 8);
    
    var n = ((Func<values_local, nint>)(main_package.Get));
    fmt.Println(n(l));
    defer([GoFunc("values.func1")] () => {
        fmt.Println("deferred", Ꮡl.Value.v);
    }, ref ᒐ);
    defer(Ꮡl.Set, (nint)9, ref ᒐ);
    var fs = slice<Action<nint>>([Ꮡl.Set, p.of(values_local.Ꮡinner).Set]);
    fs[1](10);
    fmt.Println(l.v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct interfaces_local /*@base*/;

// Go method set entry for 'local.Get()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this interfaces_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<interfaces_local, @base>(ref recvᴛ).inner.Get();

// Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref interfaces_local recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<interfaces_local, @base>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'local.String()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this interfaces_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<interfaces_local, @base>(ref recvᴛ).inner.String();

internal static partial void interfaces() {
    ref var l = ref heap<interfaces_local>(new interfaces_local(new @base(new inner(1))), out var Ꮡl);
    setter s = new interfaces_localжsetter(Ꮡl);
    s.Set(2);
    getter g = l;
    var evalᴛ1 = g.Get();
    fmt.Println(l.v, evalᴛ1, l);
    any a = Ꮡl;
    var (st, ok) = a._<setter>(ᐧ); if (ok) {
        st.Set(3);
    }
    var (_, isGetter) = ((any)l)._<getter>(ᐧ);
    var (_, isSetter) = ((any)l)._<setter>(ᐧ);
    var (_, isStringer) = a._<fmt.Stringer>(ᐧ);
    fmt.Println(l.v, isGetter, isSetter, isStringer);
    fmt.Println(reflect.TypeOf(l).NumMethod(), reflect.TypeOf(Ꮡl).NumMethod());
    fmt.Println(fmt.Sprint(l), fmt.Sprintf("%v %s"u8, Ꮡl, l));
}

internal partial struct shapes_overDeep /*deep*/;

// Go method set entry for 'overDeep.Get()', which deep promotes from an embedded field; overDeep is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static nint Get(this shapes_overDeep recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overDeep, deep>(ref recvᴛ).@base.inner.Get();

// Go method set entry for 'overDeep.Own()', which deep promotes from an embedded field; overDeep is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Own(this ref shapes_overDeep recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overDeep, deep>(ref recvᴛ).@base.Own();

// Go method set entry for 'overDeep.Set()', which deep promotes from an embedded field; overDeep is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static void Set(this ref shapes_overDeep recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overDeep, deep>(ref recvᴛ).@base.inner.Set(v);

// Go method set entry for 'overDeep.String()', which deep promotes from an embedded field; overDeep is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static @string String(this shapes_overDeep recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overDeep, deep>(ref recvᴛ).@base.inner.String();

internal partial struct shapes_overPtr /*withPtr*/;

// Go method set entry for 'overPtr.Get()', which withPtr promotes from an embedded field; overPtr is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this shapes_overPtr recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overPtr, withPtr>(ref recvᴛ).inner.Value.Get();

// Go method set entry for 'overPtr.Set()', which withPtr promotes from an embedded field; overPtr is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this shapes_overPtr recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overPtr, withPtr>(ref recvᴛ).inner.Value.Set(v);

// Go method set entry for 'overPtr.String()', which withPtr promotes from an embedded field; overPtr is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this shapes_overPtr recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overPtr, withPtr>(ref recvᴛ).inner.Value.String();

internal partial struct shapes_overIface /*withIface*/;

// Go method set entry for 'overIface.String()', which withIface promotes from an embedded field; overIface is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this shapes_overIface recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_overIface, withIface>(ref recvᴛ).Stringer.String();

internal partial struct shapes_overMutex /*dyn*/ {
    /*embed*/ public sync_package.Mutex Mutex;
}

internal partial struct shapes_again /*shapes_overMutex*/;

// Go method set entry for 'again.Lock()', which overMutex promotes from an embedded field; again is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock(this ж<shapes_again> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<shapes_again, shapes_overMutex>().of(shapes_overMutex.ᏑMutex).Lock();

// Go method set entry for 'again.TryLock()', which overMutex promotes from an embedded field; again is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryLock(this ж<shapes_again> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<shapes_again, shapes_overMutex>().of(shapes_overMutex.ᏑMutex).TryLock();

// Go method set entry for 'again.Unlock()', which overMutex promotes from an embedded field; again is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock(this ж<shapes_again> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<shapes_again, shapes_overMutex>().of(shapes_overMutex.ᏑMutex).Unlock();

internal partial struct shapes_second /*local1*/;

// Go method set entry for 'second.Get()', which local1 promotes from an embedded field; second is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this shapes_second recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_second, local1>(ref recvᴛ).inner.Get();

// Go method set entry for 'second.Set()', which local1 promotes from an embedded field; second is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref shapes_second recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_second, local1>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'second.String()', which local1 promotes from an embedded field; second is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this shapes_second recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shapes_second, local1>(ref recvᴛ).inner.String();

internal static partial void shapes() {
    ref var d = ref heap<shapes_overDeep>(new shapes_overDeep(new deep(n: 1)), out var Ꮡd);
    Ꮡd.of(shapes_overDeep.Ꮡinner).Set(1);
    var f = Ꮡd.Set;
    f(2);
    var evalᴛ1 = d.Get();
    fmt.Println(d.v, evalᴛ1, d.n);
    var i = Ꮡ(new inner(5));
    var o = new shapes_overPtr(new withPtr(i));
    var recvʗ1 = o.inner;
    var s = recvʗ1.Set;
    s(6);
    var evalᴛ2 = o.Get();
    fmt.Println(i.v, evalᴛ2);
    var w = new shapes_overIface(new withIface(Stringer: new inner(7)));
    var t = w.Stringer.String;
    fmt.Println(t(), w.Stringer.String());
    ref var x = ref heap(new shapes_again(), out var Ꮡx);
    var @lock = Ꮡx.Lock;
    var unlock = Ꮡx.Unlock;
    @lock();
    fmt.Println(Ꮡx.of(shapes_again.ᏑMutex).TryLock());
    unlock();
    fmt.Println(Ꮡx.of(shapes_again.ᏑMutex).TryLock());
    ref var y = ref heap(new shapes_second(), out var Ꮡy);
    var z = Ꮡy.Set;
    z(11);
    fmt.Println(y.v);
}

partial struct local1 /*@base*/;

// Go method set entry for 'local1.Get()', which base promotes from an embedded field; local1 is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this local1 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<local1, @base>(ref recvᴛ).inner.Get();

// Go method set entry for 'local1.Set()', which base promotes from an embedded field; local1 is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref local1 recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<local1, @base>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'local1.String()', which base promotes from an embedded field; local1 is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this local1 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<local1, @base>(ref recvᴛ).inner.String();

internal partial struct generic_local<T> /*@base*/;

// Go method set entry for 'local.Get()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get<T>(this generic_local<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<generic_local<T>, @base>(ref recvᴛ).inner.Get();

// Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set<T>(this ref generic_local<T> recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<generic_local<T>, @base>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'local.String()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String<T>(this generic_local<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<generic_local<T>, @base>(ref recvᴛ).inner.String();

internal static partial (nint, T) generic<T>(T v) {
    v = v.ΔCopy();

    ref var l = ref heap(new generic_local<T>(), out var Ꮡl);
    var f = Ꮡl.Set;
    f(12);
    return (l.Get(), v);
}

internal partial struct shadow_base /*dyn*/ {
    /*embed*/ internal inner inner;
}

internal partial struct shadow_local /*shadow_base*/;

// Go method set entry for 'local.Get()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this shadow_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shadow_local, shadow_base>(ref recvᴛ).inner.Get();

// Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref shadow_local recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<shadow_local, shadow_base>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'local.String()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this shadow_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shadow_local, shadow_base>(ref recvᴛ).inner.String();

internal partial struct shadow_localᴛ1 /*shadow_base*/;

// Go method set entry for 'local.Get()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get(this shadow_localᴛ1 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shadow_localᴛ1, shadow_base>(ref recvᴛ).inner.Get();

// Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref shadow_localᴛ1 recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<shadow_localᴛ1, shadow_base>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'local.String()', which base promotes from an embedded field; local is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this shadow_localᴛ1 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<shadow_localᴛ1, shadow_base>(ref recvᴛ).inner.String();

internal static partial void shadow() {
    ref var l = ref heap(new shadow_local(), out var Ꮡl);
    var f = Ꮡl.Set;
    f(13);
    fmt.Println(l.v);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("shadow.func1")] () => {
        ref var lΔ1 = ref heap(new shadow_localᴛ1(), out var ᏑlΔ1);
        var fΔ1 = ᏑlΔ1.Set;
        fΔ1(14);
        fmt.Println(lΔ1.v);
    })();
}

partial struct pkgIface /*withIface*/;

// Go method set entry for 'pkgIface.String()', which withIface promotes from an embedded field; pkgIface is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this pkgIface recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<pkgIface, withIface>(ref recvᴛ).Stringer.String();

internal static partial void packageLevel() {
    var w = new pkgIface(new withIface(Stringer: new inner(1)));
    var t = w.Stringer.String;
    w.Stringer = new inner(2);
    fmt.Println(t(), w.Stringer.String());
}

internal static partial void main() {
    packageLevel();
    fmt.Println(lib.Run(), lib.Generic((@string)"k", 1.5D), lib.Generic<nint, @string>(2, (@string)"v"), lib.Literal()(), lib.Value);
    values();
    interfaces();
    shapes();
    var (ᴛ1, ᴛ2) = generic((@string)"t");
    fmt.Println(ᴛ1, ᴛ2);
    shadow();
}

} // end main_package
