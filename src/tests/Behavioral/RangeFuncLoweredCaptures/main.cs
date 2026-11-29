namespace go;

using errors = errors_package;
using fmt = fmt_package;
using iter = iter_package;
using Δsync = sync_package;
using time = time_package;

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
    return [GoFunc("count.func1")] (Func<nint, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i)) {
                return;
            }
        }
    };
}

internal static iter.Seq<nint> all(this ж<box> Ꮡb) {
    return [GoFunc("(*box).all.func1")] (Func<nint, bool> yield) => {
        foreach (var (_, v) in range(Ꮡb.Value.seen)) {
            if (!yield(v)) {
                return;
            }
        }
    };
}

internal static void each(this box b, Func<nint, bool> yield) {
    foreach (var (_, v) in range(b.seen)) {
        if (!yield(v)) {
            return;
        }
    }
}

internal static iter.Seq2<nint, T> items<T>(slice<T> s) {
    var sʗ1 = s;
    return [GoFunc("items[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, v) in range(sʗ1)) {
            if (!yield(i, v)) {
                return;
            }
        }
    };
}

internal static slice<nint> loopVarWrite() {
    slice<nint> @out = default;
    foreach (var (_, vᴛ1) in range(slice<slice<nint>>([[1], [2, 3]]))) {
        var s = vᴛ1;

        foreach (var v in range<nint>(count(2).Invoke)) {
            s = append(s, v);
        }
        @out = append(@out, len(s));
    }
    foreach (var (_, vᴛ2) in range(slice<pair>([new(1, 2), new(3, 4)]))) {
        var p = vᴛ2;

        foreach (var v in range<nint>(count(3).Invoke)) {
            p.a += v;
        }
        @out = append(@out, p.a);
    }
    for (nint i = 0; i < 3; i++) {
        foreach (var v in range<nint>(count(2).Invoke)) {
            i += v;
        }
        @out = append(@out, i);
    }
    return @out;
}

internal static nint pointerParam(ref pair p, pair q) {
    foreach (var v in range<nint>(count(4).Invoke)) {
        p.a += v;
        q.b += v;
    }
    return p.a + q.b;
}

internal static nint escaping() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    var px = Ꮡx;
    var arr = array<nint>([1, 2, 3]);
    var st = new pair(1, 2);
    var m = new map<nint, nint>{};
    foreach (var v in range<nint>(count(4).Invoke)) {
        x += v;
        arr[v % 3] += v;
        st.b += v;
        m[v] = v * v;
    }
    px.Value += 100;
    return x + arr[0] + arr[1] + arr[2] + st.b + len(m) + m[3];
}

internal static (nint, nint, nint) methodValue(ж<box> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    nint t1 = 0;
    nint t2 = 0;
    nint t3 = 0;
    foreach (var v in range<nint>(Ꮡb.all().Invoke)) {
        t1 += v;
    }
    var recvʗ1 = b;
    foreach (var v in range((Func<nint, bool> p1) => recvʗ1.each(p1))) {
        t2 += v;
    }
    foreach (var v in range<nint>(b.seq.Invoke)) {
        t3 += v;
    }
    return (t1, t2, t3);
}

internal static (T last, nint n) generic<T>(slice<T> s, nint stop) {
    T last = builtin.GoZero<T>();
    nint n = default;

    foreach (var (i, v) in range<nint, T>(items<T>(s).Invoke)) {
        if (i == stop) {
            return (last, n);
        }
        last = v;
        n++;
    }
    return (last, n);
}

internal static nint closuresInBody() {
    slice<Func<nint>> fs = default;
    nint total = 0;
    foreach (var i in range<nint>(count(3).Invoke)) {
        foreach (var j in range<nint>(count(2).Invoke)) {
            fs = append(fs, [GoFunc("closuresInBody.func1")] () => i * 10 + j);
        }
    }
    foreach (var (_, f) in range(fs)) {
        total += f();
    }
    return total;
}

internal static (nint, error) inLiteral() {
    [GoFunc("inLiteral.func1")] (nint, error) f(nint limit) {
        nint sum = 0;
        foreach (var v in range<nint>(count(10).Invoke)) {
            if (v == limit) {
                return (sum, errors.New("limit"));
            }
            sum += v;
        }
        return (sum, default);
    }
    var (a, err) = f(4);
    var (b, _) = f(99);
    return (a + b, err);
}

internal static @string switchInBody(nint n) {
    @string @out = "";
    foreach (var v in range<nint>(count(n).Invoke)) {
        switch (ᐧ) {
        case {} when v is 1: {
            continue;
            break;
        }
        case {} when v is 3: {
            break;
            break;
        }
        case {} when v is 5: {
            return @out + "!"u8;
        }
        default: {
            @out += fmt.Sprint(v);
            break;
        }}

        @out += "."u8;
    }
    return @out;
}

internal static (slice<nint>, pair) complexAssign() {
    var a = new slice<nint>(2);
    pair p = default;
    nint i = 0;
    foreach (var (a[i], p.b) in range<nint, nint>(items<nint>(slice<nint>([7, 8, 9])).Invoke)) {
        p.a++;
    }
    return (a, p);
}

internal static nint keptLabeled() {
    nint total = 0;
outer:
    foreach (var i in range<nint>(count(4).Invoke)) {
        foreach (var j in range<nint>(count(4).Invoke)) {
            if (j == 2) {
                goto continue_outer;
            }
            if (i == 3) {
                goto break_outer;
            }
            total += i * 10 + j;
        }
continue_outer:;
    }
break_outer:;
    return total;
}

internal static slice<nint> /*out*/ keptDefer() {
    slice<nint> @out = default;
    GoFrame ᒐ = default;
    try {
        foreach (var v in range<nint>(count(3).Invoke)) {
            defer([GoFunc("keptDefer.func1")] () => {
                @out = append(@out, v);
            }, ref ᒐ);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return @out;
}

internal static partial nint keptPark() {
    var ch = new channel<nint>(1);
    nint total = 0;
    foreach (var v in range<nint>(count(3).Invoke)) {
        ch.ᐸꟷ(v);
        var evalᴛ1 = ᐸꟷ(ch);
        total += evalᴛ1;
    }
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    foreach (var v in range<nint>(count(2).Invoke)) {
        Ꮡwg.Add(1);
        goǃ([GoFunc("keptPark.func1")] () => {
            GoFrame ᒐ = default;
            try {
                defer(Ꮡwg.Done, ref ᒐ);
                total += v * 0;
            }
            catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
            finally { ᒐ.Run(); }
        });
        time.Sleep(time.Millisecond);
    }
    Ꮡwg.Wait();
    return total;
}

internal static partial nint goInBody() {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    nint total = 0;
    foreach (var v in range<nint>(count(5).Invoke)) {
        Ꮡwg.Add(1);
        goǃ([GoFunc("goInBody.func1")] () => {
            GoFrame ᒐ = default;
            try {
                defer(Ꮡwg.Done, ref ᒐ);
                Ꮡmu.Lock();
                total += v;
                Ꮡmu.Unlock();
            }
            catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
            finally { ᒐ.Run(); }
        });
    }
    Ꮡwg.Wait();
    return total;
}

internal static any /*r*/ panics() {
    any r = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("panics.func1")] () => {
            r = recover();
        }, ref ᒐ);
        foreach (var v in range<nint>(count(5).Invoke)) {
            if (v == 2) {
                throw panic(fmt.Sprint("boom ", v));
            }
        }
        r = default;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return r;
}

internal static nint empty() {
    nint n = 0;
    foreach (var _ᴛ1 in range<nint>(count(0).Invoke)) {
        n++;
    }
    foreach (var _ᴛ2 in range<nint>(count(3).Invoke)) {
    }
    return n;
}

internal static void main() {
    fmt.Println(loopVarWrite());
    var p = Ꮡ(new pair(1, 2));
    fmt.Println(pointerParam(ref (p).DerefOrNull(), new pair(5, 6)), p.Value);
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
    fmt.Println(keptLabeled());
    fmt.Println(keptDefer());
    fmt.Println(keptPark());
    fmt.Println(goInBody());
    fmt.Println(panics());
    fmt.Println(empty());
}

} // end main_package
