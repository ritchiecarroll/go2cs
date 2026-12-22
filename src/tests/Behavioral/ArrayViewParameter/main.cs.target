namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct state {
    internal array<byte> a = new(200);
    internal nint n;
}

internal static void mix(/*[25]*/ ж<array<uint64>> a) {
    foreach (var i in range(/* a */ 25)) {
        a.ElementRef(i) = a.ElementRef(i) * 31 + (uint64)i;
    }
}

internal static void twice(/*[25]*/ ж<array<uint64>> a) {
    mix(a);
    mix(a);
}

internal static uint64 sum(/*[25]*/ ж<array<uint64>> a) {
    uint64 s = default;
    foreach (var (_, x) in @unsafe.ArrayPointer<uint64>.Elements(a, 25)) {
        s += x;
    }
    return s;
}

internal static void reset(/*[25]*/ ж<array<uint64>> a, /*[25]*/ array<uint64> v) {
    v = v.Clone();

    @unsafe.ArrayPointer<uint64>.Store(a, v);
}

internal static uint64 copyRange(/*[25]*/ ж<array<uint64>> a) {
    uint64 s = default;
    foreach (var (i, x) in range(@unsafe.ArrayPointer<uint64>.Load(a))) {
        if (i + 1 < /* len(a) */ 25) {
            a.ElementRef(i + 1) += x;
        }
        s += x;
    }
    return s;
}

internal static uint64 liveRange(/*[25]*/ ж<array<uint64>> a) {
    uint64 s = default;
    foreach (var (i, x) in @unsafe.ArrayPointer<uint64>.Elements(a, 25)) {
        if (i + 1 < /* len(a) */ 25) {
            a.ElementRef(i + 1) += x;
        }
        s += x;
    }
    return s;
}

internal static slice<uint64> window(/*[25]*/ ж<array<uint64>> a) {
    var p = a.at<uint64>(3);
    p.Value = 42;
    return a.slice(2, 5);
}

internal static bool isNil(/*[25]*/ ж<array<uint64>> a) {
    return a == nil;
}

partial struct rstate {
    internal array<byte> a = new(200);
    internal @string name;
}

internal static void run(this ж<rstate> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var a = @unsafe.ArrayPointer<uint64>.Of(Ꮡr.Ꮡa, 25);
    twice(a);
    var evalᴛ1 = sum(a);
    fmt.Println(r.name, r.a[0], r.a[8], r.a[199], evalᴛ1);
    fmt.Println(copyRange(a), liveRange(a), r.snapshot(a)[24]);
    array<uint64> v = new(25);
    v[3] = 7;
    reset(a, v);
    var evalᴛ2 = sum(a);
    var evalᴛ3 = isNil(a);
    fmt.Println(r.a[24], r.a[25], evalᴛ2, evalᴛ3);
}

internal static /*[25]*/ array<uint64> snapshot(this ref rstate r, /*[25]*/ ж<array<uint64>> a) {
    return @unsafe.ArrayPointer<uint64>.Load(a);
}

partial struct words {
    internal uint64 a, b, c, d;
}

partial struct rs {
    internal words w;
    internal @string name;
}

internal static (uint64 s, @string msg) probe4(/*[4]*/ ж<array<uint64>> a, nint past) { uint64 s = default; @string msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("probe4.func1")] () => {
        var r = recover(); if (r != nil) {
            msg = fmt.Sprint(r);
        }
    }, ref ᒐ);
    a.ElementRef(1) += 5;
    a.ElementRef(2) = a.ElementRef(1) * 2;
    foreach (var (i, x) in @unsafe.ArrayPointer<uint64>.Elements(a, 4)) {
        s += (uint64)i * x;
    }
    foreach (var (_, x) in range(@unsafe.ArrayPointer<uint64>.Load(a))) {
        s += x;
    }
    var v = @unsafe.ArrayPointer<uint64>.Load(a);
    v[3] = 9;
    @unsafe.ArrayPointer<uint64>.Store(a, v);
    s += a.ElementRef(past);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (s, msg); }

internal static void deferred(/*[25]*/ ж<array<uint64>> a) {
    a.ElementRef(0) += 100;
}

internal static void spawned(/*[25]*/ ж<array<uint64>> a, ж<Δsync.WaitGroup> wg) {
    a.ElementRef(1) += 200;
    wg.Done();
}

internal static ж<array<uint64>> shared = ж<array<uint64>>.NilBoxOfDims(25L);

internal static uint64 global(/*[25]*/ ж<array<uint64>> a) {
    a.ElementRef(2) = 300;
    return a.ElementRef(2) + a.ElementRef(24);
}

internal static partial void sites(ж<state> d, /*[25]*/ ж<array<uint64>> m, bool useView) { GoFrame ᒐ = default; try {
    var a = m;
    if (useView) {
        a = @unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25);
    }
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ(spawned, a, Ꮡwg);
    Ꮡwg.Wait();
    defer(deferred, a, ref ᒐ);
    defer(deferred, @unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25), ref ᒐ);
    shared = m;
    if (useView) {
        shared = @unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25);
    }
    fmt.Println(global(shared));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static uint64 deref(/*[25]*/ ж<array<uint64>> a) {
    a.ElementRef(5) = 5;
    return a.ElementRef(5) + a.ElementRef(6);
}

internal static uint64 first<T>(/*[25]*/ ж<array<uint64>> a, T t) {
    return a.ElementRef(0);
}

internal static uint64 pair<T, U>(/*[25]*/ ж<array<uint64>> a, T t, U u) {
    return a.ElementRef(1) + a.ElementRef(0);
}

internal static uint64 two(this ref state d, /*[25]*/ ж<array<uint64>> a, /*[25]*/ ж<array<uint64>> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    return a.ElementRef(24) + m[24];
}

partial struct box<T> {
    internal T t;
}

internal static uint64 third<T>(this ref box<T> b, /*[25]*/ ж<array<uint64>> a) {
    return a.ElementRef(3);
}

internal static void permute(this ж<state> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    ж<array<uint64>> a = ж<array<uint64>>.NilBoxOfDims(25L);
    if ((uintptr)Ꮡd.Ꮡa % 8 != 0) {
        a = Ꮡ(new array<uint64>(25));
    } else {
        a = @unsafe.ArrayPointer<uint64>.Of(Ꮡd.Ꮡa, 25);
    }
    twice(a);
    d.n++;
}

internal static uint64 direct(this ж<state> Ꮡd) {
    return sum(@unsafe.ArrayPointer<uint64>.Of(Ꮡd.Ꮡa, 25));
}

internal static /*[25]*/ array<uint64> snapshot(this ref state d, /*[25]*/ ж<array<uint64>> a) {
    return @unsafe.ArrayPointer<uint64>.Load(a);
}

internal static void main() {
    var d = @new<state>();
    foreach (var i in range(/* d.a */ 200)) {
        d.a[i] = (byte)i;
    }
    d.permute();
    fmt.Println(d.a[0], d.a[7], d.a[8], d.a[199], d.n);
    fmt.Println(d.direct());

    var s = d.snapshot(@unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25));
    fmt.Println(s[0], s[24]);

    array<uint64> v = new(25);
    (v[0], v[24]) = (1, 2);
    reset(@unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25), v);
    fmt.Println(d.a[0], d.a[8], d.a[192], d.a[199]);

    fmt.Println(copyRange(@unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25)), liveRange(@unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25)));
    var w = window(@unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25));
    var evalᴛ1 = isNil(@unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25));
    var evalᴛ2 = isNil(ж<array<uint64>>.NilBoxOfDims(25L));
    fmt.Println(w, d.a[24], evalᴛ1, evalᴛ2);

    var r = Ꮡ(new rstate(name: "r"));
    foreach (var i in range(/* r.a */ 200)) {
        r.a[i] = (byte)(i * 3);
    }
    r.run();

    var q = Ꮡ(new rs(w: new words(1, 2, 3, 4), name: "q"));
    var (ᴛ1, ᴛ2) = probe4(@unsafe.ArrayPointer<uint64>.Of(q.Ꮡw, 4), 3);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = probe4(@unsafe.ArrayPointer<uint64>.Of(q.Ꮡw, 4), 4);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(q.w, q.name);

    ref var o = ref heap(new array<uint64>(25), out var Ꮡo);
    sites(d, Ꮡo, true);
    sites(d, Ꮡo, false);
    fmt.Println(d.a[0], d.a[8], d.a[16], d.a[199], o[0], o[1], o[2]);

    var c = @unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25);
    var c2 = c;
    ж<array<uint64>> c3 = c2;
    fmt.Println(deref(c2), deref(c3), first(c3, (@string)"s"), pair<nint, @string>(c2, 1, (@string)"s"));
    fmt.Println(((Func<ж<state>, ж<array<uint64>>, ж<array<uint64>>, uint64>)(main_package.two))(d, c, Ꮡo), (Ꮡ(new box<nint>())).third(c3));

    ref var m = ref heap(new array<uint64>(25), out var Ꮡm);
    twice(Ꮡm);
    var evalᴛ3 = sum(Ꮡm);
    fmt.Println(m[0], m[24], evalᴛ3);
    fmt.Println(copyRange(Ꮡm), liveRange(Ꮡm), window(Ꮡm), m[3]);

    siteConv(d);
    fmt.Println(d.a[0], d.a[1]);
}

internal static void deferredConv(/*[25]*/ ж<array<uint64>> a) {
    a.ElementRef(0) += 200;
}

internal static void siteConv(ж<state> d) { GoFrame ᒐ = default; try {
    defer(deferredConv, @unsafe.ArrayPointer<uint64>.Of(d.Ꮡa, 25), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
