namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using encoding;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct T {
    public nint N;
}

internal static void add(this ref T t) { t.N++; }
internal static nint get(this T t) { return t.N; }

internal static ж<Node> list(params ꓸꓸꓸnint vsʗp) {
    var vs = vsʗp.sslice();

    ж<Node> h = default;
    for (nint i = len(vs) - 1; i >= 0; i--) {
        h = Ꮡ(new Node(vs[i], h));
    }
    return h;
}

internal static @string /*s*/ show(ж<Node> Ꮡn) {
    @string s = default;
    ref var n = ref Ꮡn.DerefOrNull();

    for (; Ꮡn != nil; Ꮡn = n.next, n = ref Ꮡn.DerefOrNull()) {
        s += fmt.Sprint(n.val, " ");
    }
    return s;
}

internal static void setT(ref ж<T> q, ж<T> v) { q = v; }

[GoLazy] partial class lazyᴛinPackageVar { internal static Func<ж<T>, ж<T>, nint> inPackageVar = [GoFunc("init.func1")] (ж<T> pʗp, ж<T> o) => {
    ref var p = ref heap(pʗp, out var Ꮡp);
    var q = Ꮡp;
    q.ValueSlot = o;
    return p.N;
}; }

[GoLazy] partial class lazyᴛremove { internal static Func<ж<Node>, nint, ж<Node>> remove = [GoFunc("init.func2")] (ж<Node> headʗp, nint v) => {
    ref var head = ref heap(headʗp, out var Ꮡhead);
    for (var pp = Ꮡhead; pp.ValueSlot != nil; ) {
        if ((pp.ValueSlot).val == v) {
            pp.ValueSlot = (pp.ValueSlot).next;
        } else {
            pp = (pp.ValueSlot).Ꮡnext;
        }
    }
    return head;
}; }

internal static void store<E>(ref E p, E v) { assign(ref p, v); }

internal static Func<ж<E>, ж<E>> generic<E>(ref E a, ж<E> b) {
    return [GoFunc("generic[...].func1")] (ж<E> pʗp) => {
        ref var p = ref heap(pʗp, out var Ꮡp);
        store(ref (Ꮡp).DerefOrNull(), b);
        return p;
    };
}

internal delegate void each(ж<T> p, Action<ж<ж<T>>> use);

partial struct box {
    internal Func<ж<T>, ж<T>> fn;
}

internal static partial void literalUses() {
    ref var a = ref heap<ж<T>>(out var Ꮡa);
    a = Ꮡ(new T(1));
    var b = Ꮡ(new T(2));

    fmt.Println(show(remove(list(1, 2, 1, 3, 1), 1)));
    fmt.Println(remove(list(1), 1) == nil);

    ref var x = ref heap<nint>(out var Ꮡx);
    x = 5;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 6;
    fmt.Println(generic(ref x, Ꮡy)(Ꮡx).Value);

    [GoFunc("literalUses.func1")] ж<T> dec(ж<T> pΔ1ʗp) {
        ref var pΔ1 = ref heap(pΔ1ʗp, out var ᏑpΔ1);
        var err = json.Unmarshal(slice<byte>(@"{""N"":9}"u8), ᏑpΔ1); if (err != nil) {
            fmt.Println(err);
        }
        return pΔ1;
    }
    var evalᴛ1 = dec(nil);
    var evalᴛ2 = dec(Ꮡ(new T()));
    fmt.Println(evalᴛ1.N, evalᴛ2.N);

    [GoFunc("literalUses.func2")] nint walk(ж<Node> pΔ2ʗp) {
        ref var pΔ2 = ref heap(pΔ2ʗp, out var ᏑpΔ2);
        var q = ᏑpΔ2;
        nint s = 0;
        while (pΔ2 != nil) {
            s += (q.ValueSlot).val;
            pΔ2 = pΔ2.next;
        }
        q.ValueSlot = Ꮡ(new Node(val: 100));
        return s + pΔ2.val;
    }
    fmt.Println(walk(list(1, 2, 3)));

    var p = a;
    var bʗ1 = b;
    [GoFunc("literalUses.func3")] ж<T> @in(ж<T> pΔ3ʗp) {
        ref var pΔ3 = ref heap(pΔ3ʗp, out var ᏑpΔ3);
        var q = ᏑpΔ3;
        q.ValueSlot = bʗ1;
        return pΔ3;
    }
    fmt.Println(@in(p).N, p.N);

    [GoFunc("literalUses.func4")] ж<T> /*r*/ swap(ж<T> pΔ4ʗp, ж<T> qʗp, ж<T> _) {
        ref var r = ref heap<ж<T>>(out var Ꮡr);
        ref var pΔ4 = ref heap(pΔ4ʗp, out var ᏑpΔ4);
        ref var q = ref heap(qʗp, out var Ꮡq);
        var (pp, qq) = (ᏑpΔ4, Ꮡq);
        (pp.ValueSlot, qq.ValueSlot) = (qq.ValueSlot, pp.ValueSlot);
        var rr = Ꮡr;
        rr.ValueSlot = q;
        return r;
    }
    fmt.Println(swap(a, b, nil).N);

    ref var kept = ref heap<slice<ж<ж<T>>>>(out var Ꮡkept);
    [GoFunc("literalUses.func5")] void keep(ж<T> pΔ5ʗp) {
        ref var pΔ5 = ref heap(pΔ5ʗp, out var ᏑpΔ5);
        Ꮡkept.ValueSlot = append(Ꮡkept.ValueSlot, ᏑpΔ5);
    }
    keep(a);
    keep(b);
    kept[0].ValueSlot = Ꮡ(new T(40));
    fmt.Println((kept[0].ValueSlot).N, (kept[1].ValueSlot).N, a.N);

    var bʗ2 = b;
    [GoFunc("literalUses.func6")] (nint, nint) m(ж<T> pΔ6ʗp) {
        ref var pΔ6 = ref heap(pΔ6ʗp, out var ᏑpΔ6);
        var q = ᏑpΔ6;
        (q.ValueSlot).add();
        var n = pΔ6.ᏑN;
        n.Value += 10;
        q.ValueSlot = bʗ2;
        return (pΔ6.get(), bʗ2.N);
    }
    var (ᴛ1, ᴛ2) = m(Ꮡ(new T(1)));
    fmt.Println(ᴛ1, ᴛ2);

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literalUses.func7")] nint conc(ж<T> pΔ7ʗp) {
        ref var pΔ7 = ref heap(pΔ7ʗp, out var ᏑpΔ7);
        foreach (var i in range(4)) {
            Ꮡwg.Add(1);
            goǃ([GoFunc("literalUses.func7.1")] () => { GoFrame ᒐ = default; try {
                defer(Ꮡwg.Done, ref ᒐ);
                Ꮡmu.Lock();
                defer(Ꮡmu.Unlock, ref ᒐ);
                var q = ᏑpΔ7;
                q.ValueSlot = Ꮡ(new T((q.ValueSlot).N + i));
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        }
        Ꮡwg.Wait();
        return pΔ7.N;
    }
    fmt.Println(conc(Ꮡ(new T(0))));

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literalUses.func8")] nint nest(ж<T> pΔ8ʗp) {
        ref var pΔ8 = ref heap(pΔ8ʗp, out var ᏑpΔ8);
        [GoFunc("literalUses.func8.1")] nint f(ж<T> pΔ9ʗp) {
            ref var pΔ9 = ref heap(pΔ9ʗp, out var ᏑpΔ9);
            var qΔ1 = ᏑpΔ9;
            qΔ1.ValueSlot = Ꮡ(new T(pΔ9.N * 10));
            return pΔ9.N;
        }
        var q = ᏑpΔ8;
        q.ValueSlot = Ꮡ(new T(3));
        return f(pΔ8) + pΔ8.N;
    }
    fmt.Println(nest(a));

    var bʗ3 = b;
    var bx = new box(fn: [GoFunc("literalUses.func9")] (ж<T> pΔ10ʗp) => {
        ref var pΔ10 = ref heap(pΔ10ʗp, out var ᏑpΔ10);
        var q = ᏑpΔ10;
        q.ValueSlot = bʗ3;
        return pΔ10;
    });
    var bʗ4 = b;
    var mp = new map<@string, Func<ж<T>, ж<T>>>{["k"] = [GoFunc("literalUses.func10")] (ж<T> pΔ11ʗp) => {
        ref var pΔ11 = ref heap(pΔ11ʗp, out var ᏑpΔ11);
        store(ref (ᏑpΔ11).DerefOrNull(), bʗ4);
        return pΔ11;
    }};

    each e = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literalUses.func11")] (ж<T> pΔ12ʗp, Action<ж<ж<T>>> use) => {
        ref var pΔ12 = ref heap(pΔ12ʗp, out var ᏑpΔ12);
        use(ᏑpΔ12);
        fmt.Println(pΔ12.N);
    };
    fmt.Println(bx.fn(a) == b, mp["k"](a) == b);
    e(a, [GoFunc("literalUses.func12")] (ж<ж<T>> pp) => {
        pp.ValueSlot = Ꮡ(new T(77));
    });
    fmt.Println(a.N, b.N);

    [GoFunc("literalUses.func13")] nint arr([GoArrayDims(2)] ж<array<nint>> pΔ13ʗp) {
        ref var pΔ13 = ref heap(pΔ13ʗp, out var ᏑpΔ13);
        var q = ᏑpΔ13;
        q.ValueSlot = Ꮡ(array<nint>([7, 8]));
        pΔ13.Value[0]++;
        return pΔ13.Value[0] + /* len(p) */ 2;
    }
    [GoFunc("literalUses.func14")] nint dbl(ж<ж<T>> pΔ14ʗp) {
        ref var pΔ14 = ref heap(pΔ14ʗp, out var ᏑpΔ14);
        var q = ᏑpΔ14;
        ref var o = ref heap<ж<T>>(Ꮡ(new T(12)), out var Ꮡo);
        q.ValueSlot = Ꮡo;
        return ((pΔ14.ValueSlot).Value).N;
    }
    fmt.Println(arr(Ꮡ(new nint[]{}.array(2))), dbl(Ꮡa), a.N);

    ref var rec = ref heap<Func<ж<Node>, nint, nint>>(out var Ꮡrec);
    rec = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literalUses.func15")] (ж<Node> pΔ15ʗp, nint d) => {
        ref var pΔ15 = ref heap(pΔ15ʗp, out var ᏑpΔ15);
        var q = ᏑpΔ15;
        if (d == 0) {
            q.ValueSlot = default;
        }
        if (pΔ15 == nil) {
            return 0;
        }
        var evalᴛ3 = Ꮡrec.ValueSlot(pΔ15.next, d - 1);
        return pΔ15.val + evalᴛ3;
    };
    fmt.Println(rec(list(1, 2, 3, 4), 2));
    func([GoFunc("literalUses.func16")] (ж<T> pΔ16ʗp) => { GoFrame ᒐ = default; try {
        ref var pΔ16 = ref heap(pΔ16ʗp, out var ᏑpΔ16);
        defer([GoFunc("literalUses.func16.1")] () => {
            fmt.Println(recover() != nil, ᏑpΔ16.ValueSlot == nil);
        }, ref ᒐ);
        var q = ᏑpΔ16;
        fmt.Println((q.ValueSlot).N);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })(nil);
}

internal static partial void literalCalls() { GoFrame ᒐ = default; try {
    var (a, b) = (Ꮡ(new T(1)), Ꮡ(new T(2)));
    var bʗ1 = b;
    [GoFunc("literalCalls.func1")] nint stored(ж<T> pʗp) {
        ref var p = ref heap(pʗp, out var Ꮡp);
        var q = Ꮡp;
        q.ValueSlot = bʗ1;
        return p.N;
    }
    var bʗ2 = b;
    [GoFunc("literalCalls.func2")] nint handed(ж<T> pʗp) {
        ref var p = ref heap(pʗp, out var Ꮡp);
        setT(ref (Ꮡp).DerefOrNull(), bʗ2);
        p.add();
        return p.N;
    }
    var bʗ3 = b;
    [GoFunc("literalCalls.func3")] nint inner(ж<T> pʗp) {
        ref var p = ref heap(pʗp, out var Ꮡp);
        var bʗ4 = bʗ3;
        func([GoFunc("literalCalls.func3.1")] () => {
            var q = Ꮡp;
            q.ValueSlot = bʗ4;
        })();
        return p.N;
    }
    [GoFunc("literalCalls.func4")] nint field(ж<T> p) {
        var q = p.ᏑN;
        q.Value = 7;
        return p.N;
    }
    var bʗ5 = b;
    [GoFunc("literalCalls.func5")] nint word(ж<T> pʗp) {
        ref var p = ref heap(pʗp, out var Ꮡp);
        p = bʗ5;
        return p.N;
    }
    fmt.Println(stored(a), handed(a), inner(a), word(a), inPackageVar(a, b), a.N);
    fmt.Println(field(a), a.N);
    var bʗ6 = b;
    func([GoFunc("literalCalls.func6")] (ж<T> pʗp) => {
        ref var p = ref heap(pʗp, out var Ꮡp);
        var q = Ꮡp;
        q.ValueSlot = bʗ6;
        fmt.Println("called:", p.N);
    })(a);
    var bʗ7 = b;
    defer([GoFunc("literalCalls.func7")] (ж<T> pʗp) => {
        ref var p = ref heap(pʗp, out var Ꮡp);
        var q = Ꮡp;
        q.ValueSlot = bʗ7;
        fmt.Println("deferred:", p.N);
    }, a, ref ᒐ);
    var c = new channel<nint>(0);
    var bʗ8 = b;
    var cʗ1 = c;
    goǃ([GoFunc("literalCalls.func8")] (ж<T> pʗp) => {
        ref var p = ref heap(pʗp, out var Ꮡp);
        var q = Ꮡp;
        q.ValueSlot = bʗ8;
        cʗ1.ᐸꟷ(p.N);
    }, a);
    fmt.Println("go:", ᐸꟷ(c));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
