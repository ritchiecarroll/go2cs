namespace go;

using fmt = fmt_package;
using iter = iter_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using System.Runtime.CompilerServices;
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

internal static ж<inner> kept;

internal static void Keep(this ж<inner> Ꮡi, nint v) {
    ref var i = ref Ꮡi.DerefOrNull();

    i.v = v;
    kept = Ꮡi;
}

internal static partial void RangeAdd(this ж<inner> Ꮡi, iter.Seq<nint> seq) {
    // for v := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([GoFunc("(*inner).RangeAdd-range1")] (nint v) => {
        rangeᴛ1.Enter();
        Ꮡi.Value.v += v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

internal static partial void RangeKeep(this ж<inner> Ꮡi, iter.Seq<nint> seq) {
    kept = Ꮡi;
    // for v := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([GoFunc("(*inner).RangeKeep-range1")] (nint v) => {
        rangeᴛ1.Enter();
        Ꮡi.Value.v += v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

partial struct @base {
    /*embed*/ internal inner inner;
}

partial struct defined /*@base*/;

// Go method set entry for 'defined.Add()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static ж<inner> Add(this ж<defined> Ꮡrecvᴛ, nint n) => Ꮡrecvᴛ.Reinterpret<defined, @base>().of(@base.Ꮡinner).Add(n);

// Go method set entry for 'defined.Keep()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Keep(this ж<defined> Ꮡrecvᴛ, nint v) => Ꮡrecvᴛ.Reinterpret<defined, @base>().of(@base.Ꮡinner).Keep(v);

// Go method set entry for 'defined.RangeAdd()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void RangeAdd(this ж<defined> Ꮡrecvᴛ, iter.Seq<nint> seq) => Ꮡrecvᴛ.Reinterpret<defined, @base>().of(@base.Ꮡinner).RangeAdd(seq);

// Go method set entry for 'defined.RangeKeep()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void RangeKeep(this ж<defined> Ꮡrecvᴛ, iter.Seq<nint> seq) => Ꮡrecvᴛ.Reinterpret<defined, @base>().of(@base.Ꮡinner).RangeKeep(seq);

// Go method set entry for 'defined.Set()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref defined recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<defined, @base>(ref recvᴛ).inner.Set(v);

partial struct gbase<T> {
    /*embed*/ internal inner inner;
    internal T t;
}

partial struct gdefined<T> /*gbase<T>*/;

// Go method set entry for 'gdefined.Add()', which gbase promotes from an embedded field; gdefined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static ж<inner> Add<T>(this ж<gdefined<T>> Ꮡrecvᴛ, nint n) => Ꮡrecvᴛ.Reinterpret<gdefined<T>, gbase<T>>().of(gbase<T>.Ꮡinner).Add(n);

// Go method set entry for 'gdefined.Keep()', which gbase promotes from an embedded field; gdefined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Keep<T>(this ж<gdefined<T>> Ꮡrecvᴛ, nint v) => Ꮡrecvᴛ.Reinterpret<gdefined<T>, gbase<T>>().of(gbase<T>.Ꮡinner).Keep(v);

// Go method set entry for 'gdefined.RangeAdd()', which gbase promotes from an embedded field; gdefined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void RangeAdd<T>(this ж<gdefined<T>> Ꮡrecvᴛ, iter.Seq<nint> seq) => Ꮡrecvᴛ.Reinterpret<gdefined<T>, gbase<T>>().of(gbase<T>.Ꮡinner).RangeAdd(seq);

// Go method set entry for 'gdefined.RangeKeep()', which gbase promotes from an embedded field; gdefined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void RangeKeep<T>(this ж<gdefined<T>> Ꮡrecvᴛ, iter.Seq<nint> seq) => Ꮡrecvᴛ.Reinterpret<gdefined<T>, gbase<T>>().of(gbase<T>.Ꮡinner).RangeKeep(seq);

// Go method set entry for 'gdefined.Set()', which gbase promotes from an embedded field; gdefined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set<T>(this ref gdefined<T> recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<gdefined<T>, gbase<T>>(ref recvᴛ).inner.Set(v);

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

/*[2]*/ partial struct outers /*ж<array<outer>>*/;

internal static iter.Seq<nint> one(nint v) {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("one.func1")] (Func<nint, bool> yield) => {
        yield(v);
    };
    return (walk is {} fnᴛ1 ? new iter.Seq<nint>(fnᴛ1) : null);
}

internal static partial void main() {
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
    w.st.n.Store(7);
    fmt.Println("box store:", w.of(wrap.Ꮡn).Load());
    fmt.Println("box lock inside method held:", !w.lockInside());

    // for v := range one(101)
    var seqᴛ1 = one(101);
    var rangeᴛ1 = new golib.RangeFuncState();
    var opʗ3 = op;
    seqᴛ1([GoFunc("main-range1")] (nint v) => {
        rangeᴛ1.Enter();
        opʗ3.Ꮡbase.Ꮡinner.Keep(v);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    fmt.Println("range box:", op.v, kept == op.of(outer.Ꮡinner));
    // for v := range one(111)
    var seqᴛ2 = one(111);
    var rangeᴛ2 = new golib.RangeFuncState();
    var opʗ4 = op;
    seqᴛ2([GoFunc("main-range2")] (nint v) => {
        rangeᴛ2.Enter();
        (opʗ4.Value).@base.inner.Set(v);
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    fmt.Println("range by-ref:", op.v);
    op.v = 0;
    var evalᴛ1 = one(121);
    op.Ꮡbase.Ꮡinner.RangeKeep(evalᴛ1);
    fmt.Println("range method box:", op.v, kept == op.of(outer.Ꮡinner));
    op.v = 0;
    var evalᴛ2 = one(131);
    op.Ꮡbase.Ꮡinner.RangeAdd(evalᴛ2);
    fmt.Println("range capture box:", op.v);
    var rw = Ꮡ(new wrap());
    // for range one(0)
    var seqᴛ3 = one(0);
    var rangeᴛ3 = new golib.RangeFuncState();
    var rwʗ1 = rw;
    seqᴛ3([GoFunc("main-range3")] (nint _) => {
        rangeᴛ3.Enter();
        rwʗ1.Ꮡst.Ꮡmu.Lock();
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();
    fmt.Println("range box lock held:", !rw.of(wrap.Ꮡmu).TryLock());

    var ap = Ꮡ(new outer[]{}.array(2, () => new(nil)));
    ap.at<outer>(1).Ꮡbase.Ꮡinner.Keep(3);
    fmt.Println("index box:", ap.Value[1].v, kept == ap.at<outer>(1).of(outer.Ꮡinner));
    var f15 = ap.at<outer>(0).Ꮡbase.Ꮡinner.Set;
    f15(15);
    fmt.Println("index method value:", ap.Value[0].v);
    var p21 = ap.at<outer>(0).Ꮡbase.Ꮡinner;
    p21.v = 21;
    fmt.Println("index address:", ap.Value[0].v);
    var aap = Ꮡ(new array<outer>[]{}.array(2, () => new(2, () => new(nil))));
    aap.at<array<outer>>(1).at<outer>(0).Ꮡbase.Ꮡinner.Add(2);
    fmt.Println("index two:", aap.Value[1][0].v);
    (ap.Value)[1].@base.inner.Set(5);
    fmt.Println("index by-ref:", ap.Value[1].v);
    var aw = Ꮡ(new wrap[]{}.array(2, () => new(nil)));
    aw.at<wrap>(1).Ꮡst.Ꮡmu.Lock();
    fmt.Println("index box lock held:", !aw.at<wrap>(1).of(wrap.Ꮡmu).TryLock());

    outers np = Ꮡ(new outer[]{}.array(2, () => new(nil)));
    np.at<outer>(1).Ꮡbase.Ꮡinner.Keep(5);
    fmt.Println("defined index box:", np.Value[1].v, kept == np.at<outer>(1).of(outer.Ꮡinner));
    var f2 = np.at<outer>(1).Ꮡbase.Ꮡinner.Set;
    f2(2);
    fmt.Println("defined index method value:", np.Value[1].v);
    var p3 = np.at<outer>(0).Ꮡbase.Ꮡinner;
    p3.v = 3;
    fmt.Println("defined index address:", np.Value[0].v);
}

} // end main_package
