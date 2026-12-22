namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using crc32 = hash.crc32_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using hash;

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

partial struct point {
    internal int32 x, y;
}

partial struct state {
    internal uint32 seq;
    internal slice<nint> items;
    internal @string name;
    internal int64 n;
    internal point @in;
    internal float64 f;
    internal bool flag;
    internal uint16 last;
}

partial struct outer {
    internal @string label;
    internal state st;
    internal map<@string, nint> m;
}

partial struct inside {
    internal uint32 a, b;
    internal point p;
}

partial struct wide {
    internal int64 n;
    internal @string name;
    internal int64 m;
    internal inside @in;
}

partial struct embedded {
    /*embed*/ internal ж<outer> outer;
    /*embed*/ internal state state;
    internal uint32 k;
}

partial struct rec {
    internal @string name;
    internal uint32 n;
    internal ж<rec> next;
    internal array<uint64> w = new(2);
}

internal static readonly ж<state> Ꮡglobal = new StaticBox<state>(new state(seq: 0x0a0b0c0d, items: [1], n: 5));
internal static ref state global => ref ((StaticBox<state>)Ꮡglobal).ValueSlot;

internal static slice<byte> bytes4(ж<uint32> p) { return @unsafe.Slice(p.Reinterpret<uint32, byte>(), 4); }

internal static uint32 sum(ж<int64> p) {
    return crc32.ChecksumIEEE(@unsafe.Slice(p.Reinterpret<int64, byte>(), /* unsafe.Sizeof(*p) */ (uintptr)8));
}

internal static void churn() {
    slice<slice<byte>> keep = default;
    for (nint i = 0; i < 2000; i++) {
        var b = new slice<byte>(512);
        if (i % 4 == 0) {
            keep = append(keep, b);
        }
    }
    runtime.GC();
    runtime.KeepAlive(keep);
}

internal static void fields() {
    var st = Ꮡ(new state(seq: 0x01020304, items: [7, 8], name: "st", n: -2, @in: new point(3, 4), f: 1.5D, flag: true, last: 9));
    var stʗ1 = st;
    attempt("first field", [GoFunc("fields.func1")] () => {
        var b = @unsafe.Slice(stʗ1.Ꮡseq.Reinterpret<uint32, byte>(), 4);
        fmt.Println("first field", b);
        b[0] = 0xff;
        stʗ1.seq += 0x100;
        churn();
        b[3] = 9;
        fmt.Printf("both ways %x %v %v %v\n"u8, stʗ1.seq, b, stʗ1.items, stʗ1.name);
    });
    var stʗ2 = st;
    attempt("later fields", [GoFunc("fields.func2")] () => {
        fmt.Println("later fields", @unsafe.Slice(stʗ2.Ꮡn.Reinterpret<int64, byte>(), 8), @unsafe.Slice(stʗ2.Ꮡlast.Reinterpret<uint16, byte>(), 2),
            @unsafe.Slice(stʗ2.Ꮡf.Reinterpret<float64, byte>(), 8), @unsafe.Slice(stʗ2.Ꮡflag.Reinterpret<bool, byte>(), 1));
    });
    var stʗ3 = st;
    attempt("one element", [GoFunc("fields.func3")] () => {
        var s = @unsafe.Slice(stʗ3.Ꮡn, 1);
        s[0] = 42;
        churn();
        s[0]++;
        var evalᴛ1 = Ꮡ(s, 0) == stʗ3.Ꮡn;
        var evalᴛ2 = @unsafe.SliceData(s);
        fmt.Println("one element", stʗ3.n, evalᴛ1, evalᴛ2 == stʗ3.Ꮡn);
    });
    var stʗ4 = st;
    attempt("a struct inside", [GoFunc("fields.func4")] () => {
        var s = @unsafe.Slice(stʗ4.Ꮡin, 1);
        s[0].y = 40;
        var w = @unsafe.Slice(stʗ4.Ꮡin.Reinterpret<point, int32>(), 2);
        w[0] = 30;
        var b = @unsafe.Slice(stʗ4.Ꮡin.Reinterpret<point, byte>(), 8);
        var evalᴛ3 = @unsafe.Slice(stʗ4.Ꮡin.Ꮡy.Reinterpret<int32, byte>(), 4);
        fmt.Println("a struct inside", stʗ4.@in, w, b, evalᴛ3);
    });
    attempt("elements", [GoFunc("fields.func5")] () => {
        var recs = slice<rec>([new(name: "a", n: 1), new(name: "b", n: 0x01020304), new(name: "c", n: 3)]);
        var one = @unsafe.Slice(Ꮡ(recs, 2).Ꮡn, 1);
        var b = @unsafe.Slice(Ꮡ(recs, 1).Ꮡn.Reinterpret<uint32, byte>(), 4);
        churn();
        one[0] = 33;
        b[0] = 0;
        churn();
        fmt.Printf("elements %v %x %v %v\n"u8, recs[2].n, recs[1].n, b, recs[1].name);
        ref var arr = ref heap<array<rec>>(array<rec>([new(n: 5), new(n: 6)]), out var Ꮡarr);
        var c = bytes4(Ꮡarr.at<rec>(1).Ꮡn);
        c[1] = 1;
        fmt.Println("array element", arr[1].n, c);
    });
    var stʗ5 = st;
    attempt("nested and embedded", [GoFunc("fields.func6")] () => {
        var o = Ꮡ(new outer(label: "o", st: stʗ5.Value, m: new map<@string, nint>{["k"] = 1}));
        var b = bytes4(o.Ꮡst.Ꮡseq);
        b[2] = 0;
        var e = Ꮡ(new embedded(outer: o, state: new state(seq: 5), k: 6));
        var (c, d) = (bytes4(e.Ꮡstate.Ꮡseq), bytes4(e.Ꮡk));
        (c[0], d[0]) = (50, 60);
        var f = bytes4(e.outer.Ꮡst.Ꮡseq);
        churn();
        fmt.Printf("nested and embedded %x %v %v %v %v\n"u8, o.st.seq, e.state.seq, e.k, f, o.m);
    });
    attempt("a variable", [GoFunc("fields.func7")] () => {
        ref var local = ref heap<state>(new state(seq: 1, items: [1]), out var Ꮡlocal);
        var b = bytes4(Ꮡlocal.Ꮡseq);
        b[0] = 2;
        global.seq++;
        var g = bytes4(Ꮡglobal.Ꮡseq);
        g[3] = 0;
        fmt.Printf("a variable %v %x %v\n"u8, local.seq, global.seq, g);
    });
    var stʗ6 = st;
    attempt("a hash", [GoFunc("fields.func8")] () => {
        var h = sum(stʗ6.Ꮡn);
        stʗ6.n++;
        fmt.Println("a hash", h, sum(stʗ6.Ꮡn));
    });
    attempt("outlives its pointer", [GoFunc("fields.func9")] () => {
        var b = func([GoFunc("fields.func9.1")] slice<byte> () => {
            var q = Ꮡ(new state(seq: 0x11223344, items: [1, 2, 3], name: "gone"));
            return bytes4(q.Ꮡseq);
        })();
        churn();
        churn();
        fmt.Println("outlives its pointer", b);
    });
    attempt("runs inside a plain struct", [GoFunc("fields.func10")] () => {
        var w = Ꮡ(new wide(n: 1, name: "w", m: 2, @in: new inside(1, 2, new point(3, 4))));
        var s = @unsafe.Slice(w.Ꮡin.Ꮡa, 2);
        s[1] = 20;
        var b = @unsafe.Slice(w.Ꮡin.Ꮡb.Reinterpret<uint32, byte>(), 12);
        b[4] = 30;
        var p = @unsafe.Slice(w.Ꮡin.Ꮡp.Ꮡx, 2);
        churn();
        p[1] = 40;
        fmt.Println("runs inside a plain struct", w.Value, s, b, p, Ꮡ(s, 0) == w.Ꮡin.Ꮡa, Ꮡ(p, 0) == w.Ꮡin.Ꮡp.Ꮡx);
        var ws = slice<wide>([new(), new(@in: new inside(a: 5, b: 6))]);
        fmt.Println("in an element", @unsafe.Slice(Ꮡ(ws, 1).Ꮡin.Ꮡa, 2), @unsafe.Slice(Ꮡ(ws, 1).Ꮡin.Reinterpret<inside, uint64>(), 2));
    });
    attempt("a loop over elements", [GoFunc("fields.func11")] () => {
        var rs = new slice<rec>(5000, () => new());
        foreach (var i in range(len(rs))) {
            rs[i].n = (uint32)i;
        }
        uint32 h = default;
        foreach (var i in range(len(rs))) {
            h = h * 31 + crc32.ChecksumIEEE(bytes4(Ꮡ(rs, i).Ꮡn));
        }
        fmt.Println("a loop over elements", h);
    });
    attempt("many", [GoFunc("fields.func12")] () => {
        slice<slice<byte>> bs = default;
        slice<ж<state>> all = default;
        for (nint i = 0; i < 300; i++) {
            var q = Ꮡ(new state(seq: (uint32)i, name: fmt.Sprint(i), items: new slice<nint>(i % 7)));
            all = append(all, q);
            bs = append(bs, bytes4(q.Ꮡseq));
        }
        churn();
        nint bad = 0;
        foreach (var (i, q) in range(all)) {
            bs[i][1] = (byte)i;
            if (q.seq != ((uint32)i & 0xff | (uint32)(i & 0xff) << 8 | (uint32)((uint32)i & ~0xffff)) || q.name != fmt.Sprint(i) || len(q.items) != i % 7) {
                bad++;
            }
        }
        fmt.Println("many", bad);
    });
}

internal static void main() {
    elements();
    arrays();
    oneSize();
    windows();
    otherElements();
    numbers();
    fields();
}

} // end main_package
