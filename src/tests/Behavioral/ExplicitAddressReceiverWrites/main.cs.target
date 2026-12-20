namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using go.sync;

partial class main_package {

partial struct inner {
    internal nint v;
}

internal static void Set(this ref inner i, nint v) { i.v = v; }

internal static ж<inner> Add(this ж<inner> Ꮡi, nint n) {
    ref var i = ref Ꮡi.DerefOrNull();

    i.v += n;
    return Ꮡi;
}

partial struct @base {
    /*embed*/ internal inner inner;
}

partial struct defined /*@base*/;

// Go method set entry for 'defined.Add()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static ж<inner> Add(this ж<defined> Ꮡrecvᴛ, nint n) => Ꮡrecvᴛ.Reinterpret<defined, @base>().of(@base.Ꮡinner).Add(n);

// Go method set entry for 'defined.Set()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref defined recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<defined, @base>(ref recvᴛ).inner.Set(v);

partial struct gbase<T> {
    /*embed*/ internal inner inner;
    internal T t;
}

partial struct gdefined<T> /*gbase<T>*/;

partial struct outer {
    /*embed*/ internal @base @base;
}

partial struct st {
    internal Δsync.Mutex mu;
    internal Δsync.Once once;
    internal atomic.Int64 n;
}

partial struct wrap {
    /*embed*/ internal st st;
}

internal static bool lockInside(this ж<wrap> Ꮡw) {
    ref var w = ref Ꮡw.DerefOrNull();

    Ꮡw.Ꮡst.Ꮡmu.Lock();
    var ok = w.mu.TryLock();
    Ꮡw.Ꮡst.Ꮡmu.Unlock();
    return ok;
}

internal static Action<nint> recvValue(this ж<outer> Ꮡo) { return Ꮡo.Ꮡbase.Ꮡinner.Set; }

internal static void main() {
    defined d = new(nil);
    d.v = 30;
    d.inner.Set(31);
    fmt.Println("call:", d.v);

    ref var m = ref heap(new defined(), out var Ꮡm);
    var f = Ꮡm.of(defined.Ꮡinner).Set;
    f(41);
    fmt.Println("method value:", m.v);

    ref var g = ref heap(new gdefined<@string>(), out var Ꮡg);
    [GoFunc("main.func1")] void w1(nint v) {
        Ꮡg.of(gdefined<@string>.Ꮡinner).Set(v);
    }
    w1(42);
    fmt.Println("func literal:", g.v);
    var w2 = Ꮡg.of(gdefined<@string>.Ꮡinner).Set;
    w2(43);
    fmt.Println("field method value:", g.v);

    var op = Ꮡ(new outer());
    op.v = 50;
    var mv = op.Ꮡbase.Ꮡinner.Set;
    mv(51);
    fmt.Println("deref method value:", op.v);
    var opʗ1 = op;
    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        var opʗ2 = opʗ1;
        defer(opʗ2.Ꮡbase.Ꮡinner.Set, (nint)61, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("deref defer:", op.v);
    op.Ꮡbase.Ꮡinner.Add(10);
    fmt.Println("deref value call:", op.v);
    op.recvValue()(81);
    fmt.Println("deref receiver method value:", op.v);

    (op.Value).@base.inner.Set(91);
    fmt.Println("deref void call:", op.v);

    var w = Ꮡ(new wrap());
    w.Ꮡst.Ꮡmu.Lock();
    fmt.Println("box lock held:", !w.of(wrap.Ꮡmu).TryLock());
    w.Ꮡst.Ꮡmu.Unlock();
    fmt.Println("box lock released:", w.of(wrap.Ꮡmu).TryLock());
    w.of(wrap.Ꮡmu).Unlock();
    nint c = 0;
    w.Ꮡst.Ꮡonce.Do([GoFunc("main.func3")] () => {
        c++;
    });
    w.Ꮡst.Ꮡonce.Do([GoFunc("main.func4")] () => {
        c++;
    });
    fmt.Println("box once:", c);
    w.Ꮡst.Ꮡn.Store(7);
    fmt.Println("box store:", w.of(wrap.Ꮡn).Load());
    fmt.Println("box lock inside method held:", !w.lockInside());
}

} // end main_package
