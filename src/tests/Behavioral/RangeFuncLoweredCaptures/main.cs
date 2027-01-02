namespace go;

using errors = errors_package;
using fmt = fmt_package;
using iter = iter_package;
using Δsync = sync_package;
using time = time_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct box {
    internal nint n;
    internal slice<nint> seen;
    internal iter.Seq<nint> seq;
}

partial struct pair {
    internal nint a, b;
}

internal static iter.Seq<nint> count(nint n) {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("count.func1")] (Func<nint, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i)) {
                return;
            }
        }
    };
    return (walk is {} fnᴛ1 ? new iter.Seq<nint>(fnᴛ1) : null);
}

internal static iter.Seq<nint> all(this ж<box> Ꮡb) {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*box).all.func1")] (Func<nint, bool> yield) => {
        foreach (var (_, v) in range(Ꮡb.Value.seen)) {
            if (!yield(v)) {
                return;
            }
        }
    };
    return (walk is {} fnᴛ1 ? new iter.Seq<nint>(fnᴛ1) : null);
}

internal static partial void each(this box b, Func<nint, bool> yield) {
    foreach (var (_, v) in range(b.seen)) {
        if (!yield(v)) {
            return;
        }
    }
}

internal static iter.Seq2<nint, T> items<T>(slice<T> s) {
    var sʗ1 = s;
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("items[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, v) in range(sʗ1)) {
            if (!yield(i, v)) {
                return;
            }
        }
    };
    return (walk is {} fnᴛ1 ? new iter.Seq2<nint, T>(fnᴛ1) : null);
}

internal static partial slice<nint> loopVarWrite() {
    slice<nint> @out = default;
    foreach (var (_, vᴛ1) in range(slice<slice<nint>>([[1], [2, 3]]))) {
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        s = vᴛ1;

        // for v := range count(2)
        var seqᴛ1 = count(2);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("loopVarWrite-range1")] (nint v) => {
            rangeᴛ1.Enter();
            Ꮡs.ValueSlot = append(Ꮡs.ValueSlot, v);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        @out = append(@out, len(s));
    }
    foreach (var (_, vᴛ2) in range(slice<pair>([new(1, 2), new(3, 4)]))) {
        ref var p = ref heap(new pair(), out var Ꮡp);
        p = vᴛ2;

        // for v := range count(3)
        var seqᴛ2 = count(3);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("loopVarWrite-range2")] (nint v) => {
            rangeᴛ2.Enter();
            Ꮡp.Value.a += v;
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        @out = append(@out, p.a);
    }
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
        // for v := range count(2)
        var seqᴛ3 = count(2);
        var rangeᴛ3 = new golib.RangeFuncState();
        seqᴛ3([GoFunc("loopVarWrite-range3")] (nint v) => {
            rangeᴛ3.Enter();
            i += v;
            return rangeᴛ3.Continue();
        });
        rangeᴛ3.Exit();
        @out = append(@out, i);
        iᴛ1 = i;
    }
    return @out;
}

internal static partial nint pointerParam(ж<pair> Ꮡp, pair q) {
    ref var p = ref Ꮡp.DerefOrNull();

    // for v := range count(4)
    var seqᴛ1 = count(4);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("pointerParam-range1")] (nint v) => {
        rangeᴛ1.Enter();
        Ꮡp.Value.a += v;
        q.b += v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return p.a + q.b;
}

internal static partial nint escaping() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    var px = Ꮡx;
    ref var arr = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡarr);
    ref var st = ref heap<pair>(new pair(1, 2), out var Ꮡst);
    var m = new map<nint, nint>{};
    // for v := range count(4)
    var seqᴛ1 = count(4);
    var rangeᴛ1 = new golib.RangeFuncState();
    var mʗ1 = m;
    seqᴛ1([GoFunc("escaping-range1")] (nint v) => {
        rangeᴛ1.Enter();
        Ꮡx.Value += v;
        Ꮡarr.Value[v % 3] += v;
        Ꮡst.Value.b += v;
        mʗ1[v] = v * v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    px.Value += 100;
    return x + arr[0] + arr[1] + arr[2] + st.b + len(m) + m[3];
}

internal static partial (nint, nint, nint) methodValue(ж<box> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    nint t1 = 0;
    nint t2 = 0;
    nint t3 = 0;
    // for v := range b.all()
    var seqᴛ1 = Ꮡb.all();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("methodValue-range1")] (nint v) => {
        rangeᴛ1.Enter();
        t1 += v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for v := range b.each
    var rangeᴛ2 = new golib.RangeFuncState();
    Ꮡb.each([GoFunc("methodValue-range2")] (nint v) => {
        rangeᴛ2.Enter();
        t2 += v;
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    // for v := range b.seq
    var rangeᴛ3 = new golib.RangeFuncState();
    b.seq([GoFunc("methodValue-range3")] (nint v) => {
        rangeᴛ3.Enter();
        t3 += v;
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();
    return (t1, t2, t3);
}

internal static partial (T last, nint n) generic<T>(slice<T> s, nint stop) {
    T last = builtin.GoZero<T>();
    nint n = default;

    // for i, v := range items(s)
    var seqᴛ1 = items<T>(s);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("generic[...]-range1")] (nint i, T v) => {
        v = v.ΔCopy();
        rangeᴛ1.Enter();
        if (i == stop) {
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        }
        last = v.ΔCopy();
        n++;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return (last, n);
    }
    return (last, n);
}

internal static partial nint closuresInBody() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    nint total = 0;
    // for i := range count(3)
    var seqᴛ1 = count(3);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("closuresInBody-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(2)
        var seqᴛ2 = count(2);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("closuresInBody-range2")] (nint j) => {
            rangeᴛ2.Enter();
            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("closuresInBody.func1")] () => i * 10 + j);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    foreach (var (_, f) in range(fs)) {
        total += f();
    }
    return total;
}

internal static partial (nint, error) inLiteral() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("inLiteral.func1")] (nint, error) f(nint limit) {
        nint retᴛ1 = default;
        ref var retᴛ2 = ref heap<error>(out var Ꮡretᴛ2);
        nint sum = 0;
        // for v := range count(10)
        var seqᴛ1 = count(10);
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("inLiteral.func1-range1")] (nint v) => {
            rangeᴛ1.Enter();
            if (v == limit) {
                var evalᴛ1 = errors.New("limit");
                (retᴛ1, Ꮡretᴛ2.ValueSlot) = (sum, evalᴛ1);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            sum += v;
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -1) {
            return (retᴛ1, Ꮡretᴛ2.ValueSlot);
        }
        return (sum, default);
    }
    var (a, err) = f(4);
    var (b, _) = f(99);
    return (a + b, err);
}

internal static partial @string switchInBody(nint n) {
    @string retᴛ1 = default;
    @string @out = "";
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("switchInBody-range1")] (nint v) => {
        rangeᴛ1.Enter();
        switch (ᐧ) {
        case {} when v is 1: {
            return rangeᴛ1.Continue();
        }
        case {} when v is 3: {
            break;
            break;
        }
        case {} when v is 5: {
            retᴛ1 = @out + "!"u8;
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        }
        default: {
            var evalᴛ1 = fmt.Sprint(v);
            @out += evalᴛ1;
            break;
        }}

        @out += "."u8;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return retᴛ1;
    }
    return @out;
}

internal static partial (slice<nint>, pair) complexAssign() {
    var a = new slice<nint>(2);
    ref var p = ref heap(new pair(), out var Ꮡp);
    nint i = 0;
    // for a[i], p.b = range items([]int{…})
    var seqᴛ1 = items<nint>(slice<nint>([7, 8, 9]));
    var rangeᴛ1 = new golib.RangeFuncState();
    var aʗ1 = a;
    seqᴛ1([GoFunc("complexAssign-range1")] (nint pᴛ1, nint pᴛ2) => {
        aʗ1[i] = pᴛ1;
        Ꮡp.Value.b = pᴛ2;
        rangeᴛ1.Enter();
        Ꮡp.Value.a++;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return (a, p);
}

internal static partial nint labeledNest() {
    nint total = 0;
    // outer: for i := range count(4)
    var seqᴛ1 = count(4);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("labeledNest-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(4)
        var seqᴛ2 = count(4);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("labeledNest-range2")] (nint j) => {
            rangeᴛ2.Enter();
            if (j == 2) {
                nextᴛ1 = 1;
                return rangeᴛ2.Break();
            }
            if (i == 3) {
                nextᴛ1 = 2;
                return rangeᴛ2.Break();
            }
            total += i * 10 + j;
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 1) {
            nextᴛ1 = 0;
            return rangeᴛ1.Continue();
        }
        if (nextᴛ1 == 2) {
            nextᴛ1 = 0;
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return total;
}

internal static slice<nint> /*out*/ keptDefer() { slice<nint> @out = default; GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var v in range<nint>(count(3).Invoke, loopᴛ1)) {
        defer([GoFunc("keptDefer.func1")] () => {
            @out = append(@out, v);
        }, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

internal static partial nint keptPark() {
    var ch = new channel<nint>(1);
    nint total = 0;
    // range over func on a coroutine: body can park
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var v in range<nint>(count(3).Invoke, loopᴛ1)) {
        ch.ᐸꟷ(v);
        var evalᴛ1 = ᐸꟷ(ch);
        total += evalᴛ1;
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    // range over func on a coroutine: body can park
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var v in range<nint>(count(2).Invoke, loopᴛ2)) {
        Ꮡwg.Add(1);
        goǃ([GoFunc("keptPark.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            total += v * 0;
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        time.Sleep(time.Millisecond);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    Ꮡwg.Wait();
    return total;
}

internal static partial nint goInBody() {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    nint total = 0;
    // for v := range count(5)
    var seqᴛ1 = count(5);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("goInBody-range1")] (nint v) => {
        rangeᴛ1.Enter();
        Ꮡwg.Add(1);
        goǃ([GoFunc("goInBody.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            Ꮡmu.Lock();
            total += v;
            Ꮡmu.Unlock();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    Ꮡwg.Wait();
    return total;
}

internal static partial any /*r*/ panics() { any r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("panics.func1")] () => {
        r = recover();
    }, ref ᒐ);
    // for v := range count(5)
    var seqᴛ1 = count(5);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("panics-range1")] (nint v) => {
        rangeᴛ1.Enter();
        if (v == 2) {
            throw panic(fmt.Sprint("boom ", v));
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    r = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static partial nint empty() {
    nint n = 0;
    // for range count(0)
    var seqᴛ1 = count(0);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("empty-range1")] (nint _) => {
        rangeᴛ1.Enter();
        n++;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for range count(3)
    var seqᴛ2 = count(3);
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("empty-range2")] (nint _) => {
        rangeᴛ2.Enter();
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    return n;
}

internal static void main() {
    fmt.Println(loopVarWrite());
    var p = Ꮡ(new pair(1, 2));
    fmt.Println(pointerParam(p, new pair(5, 6)), p.Value);
    fmt.Println(escaping());
    var b = Ꮡ(new box(seen: [1, 2, 3], seq: count(4)));
    var (ᴛ1, ᴛ2, ᴛ3) = methodValue(b);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5) = generic(slice<@string>(["a", "b", "c"]), 2);
    fmt.Println(ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7) = generic(slice<float64>([1.5D]), 9);
    fmt.Println(ᴛ6, ᴛ7);
    fmt.Println(closuresInBody());
    var (ᴛ8, ᴛ9) = inLiteral();
    fmt.Println(ᴛ8, ᴛ9);
    fmt.Println(switchInBody(4), switchInBody(9));
    var (ᴛ10, ᴛ11) = complexAssign();
    fmt.Println(ᴛ10, ᴛ11);
    fmt.Println(labeledNest());
    fmt.Println(keptDefer());
    fmt.Println(keptPark());
    fmt.Println(goInBody());
    fmt.Println(panics());
    fmt.Println(empty());
    keptPanics();
}

} // end main_package
