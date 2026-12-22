namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct Words /*[2]uint32*/;

partial struct mixed {
    internal int32 k;
    internal array<byte> arr = new(4);
    internal @string s;
}

partial struct flat {
    internal uint32 a, b;
}

internal static slice<byte> bytesAt(@unsafe.Pointer p, nint n) { return @unsafe.Slice(@unsafe.Pointer.To<byte>(p), n); }

internal static void arrays() {
    ref var a = ref heap(new array<byte>(4), out var Ꮡa);
    var s = @unsafe.Slice(Ꮡa.Reinterpret<array<byte>, byte>(), 4);
    s[1] = 9;
    a[2] = 8;
    fmt.Println("array", a, s, len(s), cap(s), Ꮡelem(s, 0) == Ꮡa.Ꮡelem<byte>(0));
    bytesAt(@unsafe.Pointer.FromPinnedBox(Ꮡa), 2)[0] = 7;
    fmt.Println("part, through a function", a);

    ref var w = ref heap(new Words(), out var Ꮡw);
    @unsafe.Slice(Ꮡw.Reinterpret<Words, uint32>(), 2)[1] = 9;
    fmt.Println("defined array", w);

    ref var x = ref heap<mixed>(new mixed(k: 1, s: "s"), out var Ꮡx);
    @unsafe.Slice(Ꮡx.Ꮡarr.Reinterpret<array<byte>, byte>(), 4)[1] = 9;
    fmt.Println("array field", x);

    ref var g = ref heap(new array<array<byte>>(2, () => new(4)), out var Ꮡg);
    @unsafe.Slice(Ꮡg.at<array<byte>>(1).Reinterpret<array<byte>, byte>(), 4)[1] = 9;
    fmt.Println("array element", g);

    ref var ss = ref heap<array<@string>>(array<@string>(["a", "b"]), out var Ꮡss);
    @unsafe.Slice(Ꮡss.Reinterpret<array<@string>, @string>(), 2)[1] = "z";
    fmt.Println("strings", ss);
}

partial struct named {
    public @string S;
}

internal static void oneSize() {
    ref var a = ref heap(new array<byte>(8), out var Ꮡa);
    var i = @unsafe.Slice(Ꮡa.Reinterpret<array<byte>, int8>(), 8);
    var p = Ꮡ(array<int8>.Alias(i, 4));
    (p.Value[0], i[7]) = ((int8)(-1), (int8)(-2));
    fmt.Println("one size", a, p.Value);
    ref var ss = ref heap<array<@string>>(array<@string>(["a", "b"]), out var Ꮡss);
    @unsafe.Slice(Ꮡss.Reinterpret<array<@string>, named>(), 2)[1].S = "z";
    fmt.Println("strings as structs", ss);

    ref var k = ref heap<uint64>((uint64)0x4847464544434241UL, out var Ꮡk);
    var b = @unsafe.Slice(Ꮡk.Reinterpret<uint64, byte>(), 8);
    b.slice(0, 4, 4)[0] = (byte)'Q';
    array<byte>.AliasPointer(Ꮡ(b, 2), 4).slice()[1] = (byte)'R';
    var v = new array<byte>(b, 4);
    v[1] = (byte)'x';
    fmt.Println("array of a view", (@string)b, (@string)(v[..]));
}

internal static void windows() {
    var bs = slice<byte>([1, 2, 3, 4]);
    @unsafe.Slice((Ꮡ(array<byte>.Alias(bs, 2))).Reinterpret<array<byte>, byte>(), 2)[0] = 9;
    @unsafe.Slice((Ꮡ(array<byte>.Alias(bs[2..], 2))).Reinterpret<array<byte>, byte>(), 2)[1] = 8;
    fmt.Println("windows", bs);
    @unsafe.Slice((Ꮡ(array<byte>.Alias(bs, 2))).Reinterpret<array<byte>, byte>(), 4)[2] = 7;
    fmt.Println("past the window", bs);

    var t = new slice<byte>(10);
    var bw = Ꮡ(array<byte>.Alias(t[4..], 4));
    @unsafe.Slice(bw.Reinterpret<array<byte>, uint16>(), 2)[1] = 0x0403;
    @unsafe.Slice(bw.Reinterpret<array<byte>, uint16>(), 3)[2] = 0x0605;
    @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(bw), 3)), 3)[2] = 9;
    fmt.Println("another type over a window", t);
    var ints = slice<nint>([1, 2, 3, 4, 5, 6]);
    @unsafe.Slice((Ꮡ(array<nint>.Alias(ints[1..], 2))).Reinterpret<array<nint>, nint>(), 4)[3] = 66;
    fmt.Println("one type over a window", ints);
}

internal static void otherElements() {
    ref var pair = ref heap<array<uint32>>(new uint32[]{}.array(2), out var Ꮡpair);
    var b = @unsafe.Slice(Ꮡpair.Reinterpret<array<uint32>, byte>(), 8);
    foreach (var i in range(len(b))) {
        b[i] = 1;
    }
    pair[1] = 0;
    fmt.Println("bytes of words", pair, b[0], b[4]);

    ref var eight = ref heap(new array<byte>(8), out var Ꮡeight);
    var u = @unsafe.Slice(Ꮡeight.Reinterpret<array<byte>, uint32>(), 2);
    u[1] = 0x01010101;
    fmt.Println("words of bytes", eight);

    var keys = GoReflect.WithElemDims(new array<byte>[]{new byte[]{}.array(8), new byte[]{}.array(8)}.slice(), 8);
    @unsafe.Slice(Ꮡ(keys, 1).Reinterpret<array<byte>, uint64>(), 1)[0] = 0x0202020202020202UL;
    fmt.Println("a word of an array element", keys.OrTypedNil(8L));

    ref var x = ref heap<uint32>((uint32)0, out var Ꮡx);
    @unsafe.Slice(Ꮡx.Reinterpret<uint32, byte>(), 4)[3] = 1;
    fmt.Println("bytes of a variable", x);

    ref var f = ref heap<flat>(new flat(), out var Ꮡf);
    @unsafe.Slice(Ꮡf.Reinterpret<flat, byte>(), 8)[4] = 1;
    @unsafe.Slice(Ꮡf.Ꮡa, 2)[1]++;
    fmt.Println("bytes of a struct", f);

    var us = slice<uint32>([0, 0]);
    @unsafe.Slice(Ꮡ(us, 0).Reinterpret<uint32, byte>(), 8)[4] = 1;
    fmt.Println("bytes of elements", us);

    @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡeight), 2)), 6)[0] = 3;
    var evalᴛ1 = @unsafe.Slice(Ꮡeight.Reinterpret<array<byte>, byte>(), 0);
    fmt.Println("from the middle", eight.Clone(), len(evalᴛ1));
}

partial struct Point {
    public int32 X, Y;
}

internal static slice<byte> bytesOf<T>(slice<T> s) {
    T z = builtin.GoZero<T>();
    return @unsafe.Slice(@unsafe.SliceData(s).Reinterpret<T, byte>(), len(s) * (nint)@unsafe.Sizeof(z));
}

internal static void elements() {
    var pts = slice<Point>([new(1, 2), new(3, 4)]);
    var b = @unsafe.Slice(Ꮡ(pts, 0).Reinterpret<Point, byte>(), 16);
    b[0] = 9;
    fmt.Println("struct as bytes", pts, b[0]);
    @unsafe.Slice(Ꮡ(pts, 1).Reinterpret<Point, byte>(), 8)[4] = 7;
    @unsafe.Slice(Ꮡ(pts, 0).Reinterpret<Point, int32>(), 4)[1] = 8;
    fmt.Println("struct as int32", pts);
    @unsafe.Slice(@unsafe.SliceData(pts).Reinterpret<Point, byte>(), 16)[8] = 6;
    fmt.Println("SliceData", pts);
    pts[0].X = 5;
    fmt.Println("read back", b[0], len(b), cap(b));

    var u16 = slice<uint16>([1, 2, 3]);
    @unsafe.Slice(Ꮡ(u16, 1).Reinterpret<uint16, byte>(), 4)[2] = 9;
    var f32 = slice<float32>([1F, 2F]);
    copy(@unsafe.Slice(Ꮡ(f32, 0).Reinterpret<float32, byte>(), 8)[4..], slice<byte>([0, 0, 0x40, 0x40]));
    var ints = slice<nint>([1, 2]);
    @unsafe.Slice(Ꮡ(ints, 0).Reinterpret<nint, byte>(), 16)[8] = 9;
    var bools = slice<bool>([false, false]);
    @unsafe.Slice(Ꮡ(bools, 0).Reinterpret<bool, byte>(), 2)[1] = 1;
    var c64 = slice<complex64>([1F + 2F.i(), 3F + 4F.i()]);
    @unsafe.Slice(Ꮡ(c64, 0).Reinterpret<complex64, float32>(), 4)[3] = 9F;
    fmt.Println("others", u16, f32, ints, bools, c64);

    var raw = slice<byte>([1, 0, 2, 0, 3, 0, 4, 0]);
    @unsafe.Slice(Ꮡ(raw, 2).Reinterpret<byte, uint16>(), 3)[0] = 0x0909;
    fmt.Println("bytes as uint16", raw);

    var g = new slice<int32>(3, 8);
    copy(bytesOf(g[1..]), slice<byte>([1, 0, 0, 0, 2]));
    fmt.Println("generic", g);
    runtime.GC();
    fmt.Println("after a collection", b[0], b[8], pts);
}

partial struct Δrecord {
    internal int32 n;
    internal array<byte> name = new(12);
    internal int32 tail;
}

internal static readonly @string text = ((@string)(new byte[]{0x61, 0x20, 0x73, 0x74, 0x72, 0x69, 0x6e, 0x67, 0x20, 0x63, 0x6f, 0x6e, 0x73, 0x74, 0x61, 0x6e, 0x74, 0x00, 0x61, 0x6e, 0x64, 0x20, 0x6d, 0x6f, 0x72, 0x65, 0x00}));

internal static uintptr strlen(uintptr s) {
    var p = s;
    for (;;) {
        var chunk = 4096 - p % 4096;
        var b = @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)p), chunk);
        nint i = bytes.IndexByte(b, 0); if (i >= 0) {
            return p + (uintptr)i - s;
        }
        p += chunk;
    }
}

internal static @string goString(uintptr s) {
    var n = strlen(s);
    return (@string)(@unsafe.Pointer.View<byte>((@unsafe.Pointer)s, 0, (nint)(n), (nint)(n), 1073741824));
}

internal static @string goString2(uintptr s) { return @unsafe.String(@unsafe.Pointer.To<byte>((@unsafe.Pointer)s), strlen(s)); }

internal static void attempt(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC");
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void numbers() {
    attempt("constant", [GoFunc("numbers.func1")] () => {
        var p = (uintptr)@unsafe.StringData(text);
        fmt.Println("constant", strlen(p), goString(p), goString2(p), strlen(p + 2), goString(p + 18));
    });
    attempt("bytes", [GoFunc("numbers.func2")] () => {
        var b = slice<byte>("hello\x00world\x00"u8);
        var p = (uintptr)Ꮡ(b, 0);
        fmt.Println("bytes", strlen(p), goString(p), strlen(p + 6), goString2(p + 6));
        var w = @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)p), 4096 - p % 4096);
        w[1] = (byte)'E';
        b[2] = (byte)'L';
        fmt.Println("shared", (@string)(b[..5]), (@string)(w[..5]));
        var x = @unsafe.Pointer.To<int8>((@unsafe.Pointer)p);
        var y = @unsafe.Slice(x.Reinterpret<int8, byte>(), 4096 - p % 4096);
        y[0] = (byte)'H';
        fmt.Println("through int8", (@string)(b[..5]));
        runtime.KeepAlive(b);
    });
    attempt("field", [GoFunc("numbers.func3")] () => {
        var r = Ꮡ(new Δrecord(n: 1, tail: 7));
        copy(r.name[..], "field\x00"u8);
        var p = (uintptr)r.at(main_package.Δrecord.Ꮡname, 0);
        fmt.Println("field", strlen(p), goString(p));
        var q = (uintptr)r.Ꮡname;
        fmt.Println("field array", strlen(q), goString2(q));
        runtime.KeepAlive(r.OrTypedNil());
    });
    attempt("words", [GoFunc("numbers.func4")] () => {
        ref var k = ref heap<uint64>((uint64)0x0000000044434241, out var Ꮡk);
        var p = (uintptr)Ꮡk;
        fmt.Println("words", strlen(p), goString(p));
        runtime.KeepAlive(Ꮡk);
    });
    attempt("kept array", [GoFunc("numbers.func5")] () => {
        var b = slice<byte>("kept\x00"u8);
        var p = (uintptr)Ꮡ(b, 0);
        var x = @unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)p, 1073741824);
        fmt.Println("kept array", (@string)(x.slice(0, 4, 4)));
        fmt.Println("kept array", x.ElementRef(1));
        runtime.KeepAlive(b);
    });
    attempt("words over bytes", [GoFunc("numbers.func6")] () => {
        var b = new slice<byte>(16);
        var p = (uintptr)Ꮡ(b, 0);
        var u = @unsafe.Slice(@unsafe.Pointer.To<uint32>((@unsafe.Pointer)p), 1024);
        u[1] = 0x01020304;
        var q = @unsafe.Pointer.To<uint32>((@unsafe.Pointer)p);
        var z = @unsafe.Slice(q.Reinterpret<uint32, uint16>(), 1024);
        fmt.Println("words over bytes", b, z[2]);
        runtime.KeepAlive(b);
    });
    attempt("last bytes of a page", [GoFunc("numbers.func7")] () => {
        var b = new slice<byte>(3 * 4096);
        var p = (uintptr)Ꮡ(b, 0);
        var end = (uintptr)((p + 4095) & ~(uintptr)4095) + 4096;
        nint i = (nint)(end - p);
        copy(b.slice(i - 3), "xyz-over\x00"u8);
        var s = (uintptr)Ꮡ(b, i - 3);
        fmt.Println("page", s % 4096, strlen(s), goString(s));
        runtime.KeepAlive(b);
    });
}

internal static void main() {
    elements();
    arrays();
    oneSize();
    windows();
    otherElements();
    numbers();
}

} // end main_package
