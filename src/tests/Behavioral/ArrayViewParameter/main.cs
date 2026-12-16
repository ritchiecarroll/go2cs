namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct state {
    internal array<byte> a = new(200);
    internal nint n;
}

internal static void mix(/*[25]*/ ж<array<uint64>> a) {
    foreach (var i in range(25)) {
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
        if (i + 1 < 25) {
            a.ElementRef(i + 1) += x;
        }
        s += x;
    }
    return s;
}

internal static uint64 liveRange(/*[25]*/ ж<array<uint64>> a) {
    uint64 s = default;
    foreach (var (i, x) in @unsafe.ArrayPointer<uint64>.Elements(a, 25)) {
        if (i + 1 < 25) {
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
    foreach (var i in range(len(d.a))) {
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
    foreach (var i in range(len(r.a))) {
        r.a[i] = (byte)(i * 3);
    }
    r.run();

    ref var m = ref heap(new array<uint64>(25), out var Ꮡm);
    twice(Ꮡm);
    var evalᴛ3 = sum(Ꮡm);
    fmt.Println(m[0], m[24], evalᴛ3);
    fmt.Println(copyRange(Ꮡm), liveRange(Ꮡm), window(Ꮡm), m[3]);
}

} // end main_package
