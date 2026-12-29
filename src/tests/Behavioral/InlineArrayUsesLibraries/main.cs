namespace go;

using bytes = bytes_package;
using hmac = crypto.hmac_package;
using sha256 = crypto.sha256_package;
using subtle = crypto.subtle_package;
using base64 = encoding.base64_package;
using fmt = fmt_package;
using maphash = hash.maphash_package;
using Δio = io_package;
using maps = maps_package;
using bits = math.bits_package;
using reflect = reflect_package;
using slices = slices_package;
using strings = strings_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using crypto;
using encoding;
using go.arrays;
using go.golib;
using hash;
using iter = iter_package;
using math;
using Δhash = hash_package;

partial class main_package {

partial struct Hash /*[32]byte*/;
partial struct Row /*[5]float32*/;
partial struct Grid /*[3]Row*/;
partial struct Kind /*num:uint8*/;
[global::go.golib.GoInlineLayout(Size = 4, Align = 2), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct Pt {
    [FieldOffset(0)] public int16 X;
    [FieldOffset(2)] public int16 Y;
}

public static void Add(this ref Pt p, int16 d) {
    p.X += d;
    p.Y -= d;
}

public static nint Sum(this Pt p) { return (nint)p.X + (nint)p.Y; }
public static ж<float32> At(this ref Grid g, nint i, nint j) { return Ꮡ(g.Value[i].Value, j); }
public static Grid /*r*/ T(this Grid g) {
    Grid r = default;
    g = g.Clone();

    foreach (var i in range(len(g))) {
        r[(i + 1) % 3].Assign(g[i]);
    }
    return r;
}

public static @string Short(this Hash h) {
    h = h.Clone();

    return base64.StdEncoding.EncodeToString(h[..3]);
}

[global::go.golib.GoInlineLayout(Size = 10, Align = 2), StructLayout(LayoutKind.Explicit, Size = 10)] public partial struct S_T /*dyn*/ {
    [FieldOffset(0)] public array2<Pt> A;
    [FieldOffset(8)] public uint8 B;
}

[global::go.golib.GoInlineLayout(Size = 192, Align = 8), StructLayout(LayoutKind.Explicit, Size = 192)] partial struct S {
    [FieldOffset(0)] public int16 N;
    [FieldOffset(2)] public Kind K;
    [FieldOffset(3)] [GoInlineArrayNamed<Hash>] public array32<byte> H;
    [FieldOffset(36)] [GoInlineArrayNamed<Grid>] public array3<array5<float32>> G;
    [FieldOffset(96)] public array7<Kind> Ks;
    [FieldOffset(104)] public array3<Pt> P;
    [FieldOffset(116)] public array3<bool> B;
    [FieldOffset(120)] public array2<complex128> C;
    [FieldOffset(152)] public array1<Pt> O;
    [FieldOffset(160)] public array2<nint> I;
    [FieldOffset(176)] public S_T T;
}

public static void Fill(this ref S s) {
    foreach (var i in range(/* s.H */ 32)) {
        s.H[i] = (byte)i;
    }
}

public static S Copy(this S s) {
    s.H[0] = 200;
    return s;
}

public static slice<Row> Rows(this ref S s) { return GoReflect.WithElemDims(new Row[]{new Row(s.G[0].ΔCopy()), new Row(s.G[1].ΔCopy()), new Row(s.G[2].ΔCopy())}.slice(), 5); }

internal static ж<S> fresh() {
    var s = Ꮡ(new S(K: 3, G: new array3<array5<float32>>(new array5<float32>(1F, 2F, 3F, 4F, 5F), default, new array5<float32>(9F)), Ks: new array7<Kind>(1, 2, 3, 4, 5, 6, 7), P: new array3<Pt>(new(1, 2), new(3, 4), new(5, 6)), B: new array3<bool>(true, false, true), C: new array2<complex128>(1D + 2D.i(), 3D), I: new array2<nint>(5, 6)));
    s.Fill();
    s.T.A[1].Y = 4;
    return s;
}

partial struct S2 /*S*/;
partial struct Gen<T> {
    public array<T> V = new(3);
    public int8 N;
}

public static ж<T> Ptr<T>(this ref Gen<T> g, nint i) { return Ꮡ(g.V, i); }

partial struct Outer {
    /*embed*/ public ж<S> S;
    public array<S> L = new(2, () => new());
}

internal static readonly ж<S> Ꮡg = new StaticBox<S>(new S());
internal static ref S g => ref ((StaticBox<S>)Ꮡg).ValueSlot;
internal static nint order;
internal static any sink;

internal static void @try(@string n, Func<ж<S>, any> f) { GoFrame ᒐ = default; try {
    order++;
    var x = fresh();
    var xʗ1 = x;
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            var evalᴛ1 = fmt.Sprint(e);
            var evalᴛ2 = strings.ReplaceAll(evalᴛ1, "\n", " ");
            fmt.Println(order, n, "panic:", evalᴛ2, "|", xʗ1.Value);
        }
    }, ref ᒐ);
    var r = f(x);
    fmt.Println(order, n, r, "|", x.Value);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static (Hash, Row) two() { return (new Hash(new byte[]{1, 2}.array(32)), new Row(new float32[]{8F, 8F}.array(5))); }

internal static void main() {
    fmt.Println(~Ꮡg.Reinterpret<S, int16>(), /* unsafe.Sizeof(g) */ (uintptr)192, /* unsafe.Offsetof(g.P) */ (uintptr)104, /* unsafe.Offsetof(g.T) */ (uintptr)176, /* unsafe.Alignof(g) */ (uintptr)8);
    ref var g1 = ref heap(new Gen<uint16>(), out var Ꮡg1);
    fmt.Println(~Ꮡg1.Reinterpret<Gen<uint16>, uint16>(), /* unsafe.Sizeof(g1) */ (uintptr)8);
    @try("sha256", [GoFunc("main.func1")] (ж<S> x) => {
        x.H = sha256.Sum256(slice<byte>("a"u8));
        var evalᴛ1 = slice<byte>("a"u8);
        var evalᴛ2 = sha256.Sum256(evalᴛ1);
        return new Hash(x.H.ΔCopy()) == ((Hash)(evalᴛ2));
    });
    @try("sha256 of it", [GoFunc("main.func2")] (ж<S> x) => {
        var s = sha256.Sum256(x.ᏑH.ΔInlineSlice<byte>()[..]);
        copy(ref x.H, 4, 32, s[..4]);
        return s[..4];
    });
    @try("hmac", [GoFunc("main.func3")] (ж<S> x) => {
        var m = hmac.New(sha256.New, x.ᏑH.ΔInlineSlice<byte>()[..]);
        m.Write(x.ᏑH.ΔInlineSlice<byte>()[8..16]);
        var r = m.Sum(x.ᏑH.ΔInlineSlice<byte>()[..0]);
        return fmt.Sprint(len(r), hmac.Equal(r, x.ᏑH.ΔInlineSlice<byte>()[..]));
    });
    @try("subtle", [GoFunc("main.func4")] (ж<S> x) => fmt.Sprint(subtle.ConstantTimeCompare(x.ᏑH.ΔInlineSlice<byte>()[..], x.ᏑH.ΔInlineSlice<byte>()[..]), subtle.XORBytes(x.ᏑH.ΔInlineSlice<byte>()[..4], x.ᏑH.ΔInlineSlice<byte>()[4..], x.ᏑH.ΔInlineSlice<byte>()[8..12])));
    @try("base64", [GoFunc("main.func5")] (ж<S> x) => {
        var (n, err) = base64.StdEncoding.Decode(x.ᏑH.ΔInlineSlice<byte>()[..], slice<byte>("AQIDBAUG"u8));
        return fmt.Sprint(n, err, new Hash(x.H.ΔCopy()).Short());
    });
    @try("read full", [GoFunc("main.func6")] (ж<S> x) => {
        var (n, err) = Δio.ReadFull(new strings_ReaderжReader(strings.NewReader("0123456789")), x.ᏑH.ΔInlineSlice<byte>()[3..7]);
        return fmt.Sprint(n, err);
    });
    @try("read full pointer", [GoFunc("main.func7")] (ж<S> x) => {
        var b = x.ᏑH.ΔInlineArray<byte>().Reinterpret<array<byte>, Hash>();
        var (n, err) = Δio.ReadFull(new strings_ReaderжReader(strings.NewReader("0123456789")), b.Value[..2]);
        return fmt.Sprint(n, err);
    });
    @try("two results", [GoFunc("main.func8")] (ж<S> x) => {
        var (ᴛ1, ᴛ2) = two();
        (x.H, x.G[1]) = ((array<byte>)ᴛ1, (array<float32>)ᴛ2);
        return default;
    });
    @try("two results by index", [GoFunc("main.func9")] (ж<S> x) => {
        nint i = 2;
        var (ᴛ3, ᴛ4) = two();
        (_, x.G[i]) = (ᴛ3, (array<float32>)ᴛ4);
        return default;
    });
    @try("grid value method", [GoFunc("main.func10")] (ж<S> x) => {
        x.G = ((array<Row>)new Grid(x.G.ΔSelect(static Δe1 => new Row(Δe1.ΔCopy()))).T()).ΔSelect(static Δe1 => (array5<float32>)(array<float32>)Δe1);
        return new Grid(x.G.ΔSelect(static Δe1 => new Row(Δe1.ΔCopy()))).T().T() == new Grid(x.G.ΔSelect(static Δe1 => new Row(Δe1.ΔCopy())));
    });
    @try("grid rows", [GoFunc("main.func11")] (ж<S> x) => {
        var r = x.Rows();
        r[1][1] = 4F;
        ref var rᴛ1 = ref r[0];
        ref var rᴛ3 = ref r[2];
        (var rᴛ2, var rᴛ4) = (r[2].Clone(), r[0].Clone());
        rᴛ1.Assign(rᴛ2);
        rᴛ3.Assign(rᴛ4);
        return len(r);
    });
    @try("grid row pointer", [GoFunc("main.func12")] (ж<S> x) => {
        var p = x.ᏑG.ΔInlineArray<array5<float32>>().at<array5<float32>>(2).ΔInlineArray<float32>().Reinterpret<array<float32>, Row>();
        p.Value[4] = 1F;
        var q = p.Value.Clone();
        q[0] = 0F;
        return q.Clone();
    });
    @try("grid range rows", [GoFunc("main.func13")] (ж<S> x) => {
        var t = (float32)0F;
        foreach (var (_, vᴛ1) in range(new Grid(x.G.ΔSelect(static Δe1 => new Row(Δe1.ΔCopy()))))) {
            var r = vᴛ1.Clone();

            foreach (var (_, v) in range(r.ΔRangeSnapshot())) {
                t += v;
            }
        }
        return t;
    });
    @try("grid compare", [GoFunc("main.func14")] (ж<S> x) => fmt.Sprint(x.G == new array3<array5<float32>>(), x.G[1] == new array5<float32>(), x.G[0] == x.G[2]));
    @try("elements of a method", [GoFunc("main.func15")] (ж<S> x) => {
        x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1).Add(3);
        foreach (var i in range(/* x.P */ 3)) {
            x.ᏑP.ΔInlineArray<Pt>().at<Pt>(i).Add((int16)i);
        }
        return x.P[2].Sum();
    });
    @try("range copy of element", [GoFunc("main.func16")] (ж<S> x) => {
        nint t = 0;
        foreach (var (_, vᴛ2) in range(x.P.ΔRangeSnapshot())) {
            var p = vᴛ2;

            p.Add(5);
            t += p.Sum();
        }
        return t;
    });
    @try("range pointers of elements", [GoFunc("main.func17")] (ж<S> x) => {
        slice<ж<Pt>> ps = default;
        foreach (var i in range(/* x.P */ 3)) {
            ps = append(ps, x.ᏑP.ΔInlineArray<Pt>().at<Pt>(i));
        }
        ps[1].X = 50;
        return ps[1] == x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1);
    });
    @try("closures over range", [GoFunc("main.func18")] (ж<S> x) => {
        slice<Action> f = default;
        foreach (var (_, vᴛ3) in range(x.P.ΔRangeSnapshot())) {
            ref var p = ref heap(new Pt(), out var Ꮡp);
            p = vᴛ3;

            var pʗ1 = p;
            f = append(f, [GoFunc("main.func18.1")] () => {
                x.P[0].X += pʗ1.X;
            });
        }
        foreach (var (_, h) in range(f)) {
            h();
        }
        return default;
    });
    @try("element field assign", [GoFunc("main.func19")] (ж<S> x) => {
        (x.P[2].X, x.P[2].Y) = (x.P[2].Y, x.P[2].X);
        x.P[0].X++;
        x.P[0].Y *= 3;
        return default;
    });
    @try("method value of element", [GoFunc("main.func20")] (ж<S> x) => {
        var recvʗ1 = x.P[1];
        var a = x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1).Add;
        var s = [GoWrapper("Pt.Sum-fm")] () => recvʗ1.Sum();
        x.P[1].X = 10;
        a(1);
        return s();
    });
    @try("index by kind", [GoFunc("main.func21")] (ж<S> x) => fmt.Sprint(x.Ks[x.K], x.Ks[((Kind)1)], x.Ks[/* len(x.Ks) */ 7 - 1]));
    @try("ks slices", [GoFunc("main.func22")] (ж<S> x) => {
        var (i, ok) = slices.BinarySearch(x.ᏑKs.ΔInlineSlice<Kind>()[..], (Kind)4);
        return fmt.Sprint(i, ok, slices.Contains(x.ᏑKs.ΔInlineSlice<Kind>()[2..], (Kind)1), slices.Compact<slice<Kind>, Kind>(x.ᏑKs.ΔInlineSlice<Kind>()[..]));
    });
    @try("bools", [GoFunc("main.func23")] (ж<S> x) => {
        x.B[1] = !x.B[0] || x.B[2];
        nint n = 0;
        foreach (var (_, b) in range(x.B.ΔRangeSnapshot())) {
            if (b) {
                n++;
            }
        }
        return n;
    });
    @try("complex", [GoFunc("main.func24")] (ж<S> x) => {
        x.C[0] *= x.C[0];
        return real(x.C[0]) + imag(x.C[0]);
    });
    @try("one", [GoFunc("main.func25")] (ж<S> x) => {
        x.O[0].X = 4;
        var o = x.O.ΔCopy();
        o[0].Y = 1;
        var p = x.ᏑO.ΔInlineArray<Pt>().at<Pt>(0);
        p.Y = 9;
        return o.Clone();
    });
    @try("ints", [GoFunc("main.func26")] (ж<S> x) => {
        (x.I[0], x.I[1]) = (x.I[1], x.I[0]);
        return fmt.Sprint(bits.Len((nuint)x.I[0]), max(x.I[0], x.I[1]), min(x.I[0], 1));
    });
    @try("anonymous struct", [GoFunc("main.func27")] (ж<S> x) => {
        x.T.A[0] = new Pt(1, 1);
        var t = x.T;
        t.A[1].X = 3;
        x.T.B = 8;
        var u = x.ᏑT;
        (~u).A[1].Y = 2;
        return t;
    });
    @try("method on S", [GoFunc("main.func28")] (ж<S> x) => {
        ref var y = ref heap<S>(x.Copy(), out var Ꮡy);
        x.H[1] = 100;
        return fmt.Sprint(Ꮡy.ᏑH.ΔInlineSlice<byte>()[..2], y == x.Value);
    });
    @try("defined struct", [GoFunc("main.func29")] (ж<S> x) => {
        ref var y = ref heap<S2>((S2)(x.Value), out var Ꮡy);
        y.H[0] = 1;
        var z = x.Reinterpret<S, S2>();
        z.Value.H[2] = 77;
        return Ꮡy.of(S2.ᏑH).ΔInlineSlice<byte>()[..3];
    });
    @try("embedded pointer", [GoFunc("main.func30")] (ж<S> x) => {
        var o = new Outer(S: x);
        o.H[1] = 9;
        o.L[1] = x.Value;
        o.L[1].P[0].X = 44;
        o.S.G[0][0] = 6F;
        var q = o.ΔClone();
        q.L[0].H[0] = 5;
        return fmt.Sprint(o.L[1].P.ΔCopy(), o.L[0].H[0], q.H[1]);
    });
    @try("generic struct", [GoFunc("main.func31")] (ж<S> x) => {
        Gen<uint16> v = new();
        v.Ptr(1).Value = 5;
        var w = v.ΔClone();
        w.V[1]++;
        Gen<Pt> s = new();
        s.Ptr(2).X = 1;
        return fmt.Sprint(v, w, s, v == w);
    });
    @try("slice of S", [GoFunc("main.func32")] (ж<S> x) => {
        var l = slice<S>([x.Value]);
        l = slices.Insert(l, 0, x.Value);
        l[0].H[0] = 11;
        var p = Ꮡ(l, 1);
        p.H[0] = 12;
        var l2 = slices.Clone<slice<S>, S>(l);
        l2[0].H[0] = 13;
        return fmt.Sprint(l[0].H[0], l[1].H[0], l2[0].H[0]);
    });
    @try("map of S", [GoFunc("main.func33")] (ж<S> x) => {
        var m = new map<@string, S>{["a"] = x.Value};
        var y = m["a"];
        y.H[0] = 9;
        m["b"] = y;
        var n = maps.Clone<map<@string, S>, @string, S>(m);
        return fmt.Sprint(m["a"].H[0], n["b"].H[0], m["a"].P[1].X, /* len(m["zz"].H) */ (nint)32);
    });
    @try("map of hash", [GoFunc("main.func34")] (ж<S> x) => {
        var m = GoReflect.WithMapKeyDims(new map<Hash, slice<nint>>{}, 32);
        m[new Hash(x.H.ΔCopy())] = append(m[new Hash(x.H.ΔCopy())], (nint)1);
        m[new Hash(x.H.ΔCopy())] = append(m[new Hash(x.H.ΔCopy())], (nint)2);
        x.H[0]++;
        var (_, ok) = m[new Hash(x.H.ΔCopy()), ꟷ];
        return fmt.Sprint(ok, len(m));
    });
    @try("map of pointers", [GoFunc("main.func35")] (ж<S> x) => {
        var m = new map<ж<Pt>, nint>{[x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1)] = 1};
        m[x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1)]++;
        m[x.ᏑP.ΔInlineArray<Pt>().at<Pt>(2)]++;
        return fmt.Sprint(len(m), m[x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1)]);
    });
    @try("maphash", [GoFunc("main.func36")] (ж<S> x) => {
        var s = maphash.MakeSeed();
        return maphash.Comparable(s, x.Value) == maphash.Comparable(s, fresh().Value) && maphash.Bytes(s, x.ᏑH.ΔInlineSlice<byte>()[..]) == maphash.Bytes(s, fresh().ᏑH.ΔInlineSlice<byte>()[..]);
    });
    @try("waitgroup", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func37")] (ж<S> x) => {
        ref var w = ref heap(new Δsync.WaitGroup(), out var Ꮡw);
        foreach (var i in range(/* x.H */ 32)) {
            Ꮡw.Add(1);
            goǃ([GoFunc("main.func37.1")] () => { GoFrame ᒐ = default; try {
                defer(Ꮡw.Done, ref ᒐ);
                x.H[i] = (byte)(31 - i);
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        }
        Ꮡw.Wait();
        return x.H[31];
    });
    @try("pool", [GoFunc("main.func38")] (ж<S> x) => {
        ref var p = ref heap<Δsync.Pool>(new Δsync.Pool(New: [GoFunc("main.func38.1")] () => @new<S>()), out var Ꮡp);
        var y = Ꮡp.Get()._<ж<S>>();
        y.H = x.H;
        y.H[0] = 1;
        Ꮡp.Put(y.OrTypedNil());
        return y.ᏑH.ΔInlineSlice<byte>()[..2];
    });
    @try("iterators", [GoFunc("main.func39")] (ж<S> x) => {
        ref var o = ref heap<slice<nint>>(out var Ꮡo);
        // for i, k := range slices.Backward(x.Ks[:])
        var seqᴛ1 = slices.Backward<slice<Kind>, Kind>(x.ᏑKs.ΔInlineSlice<Kind>()[..]);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("main.func39-range1")] (nint i, Kind k) => {
            rangeᴛ1.Enter();
            Ꮡo.ValueSlot = append(Ꮡo.ValueSlot, i * (nint)k);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        // for c := range slices.Chunk(x.H[:9], 4)
        var seqᴛ2 = slices.Chunk<slice<byte>, byte>(x.ᏑH.ΔInlineSlice<byte>()[..9], 4);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("main.func39-range2")] (slice<byte> c) => {
            rangeᴛ2.Enter();
            Ꮡo.ValueSlot = append(Ꮡo.ValueSlot, len(c));
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        return Ꮡo.ValueSlot;
    });
    @try("goto", [GoFunc("main.func40")] (ж<S> x) => {
        nint i = 0;
again:
        x.Ks[i]++;
        i++; if (i < /* len(x.Ks) */ 7) {
            goto again;
        }
        return i;
    });
    @try("three index", [GoFunc("main.func41")] (ж<S> x) => {
        var s = x.ᏑH.ΔInlineSlice<byte>().slice(2, 4, 5);
        s = append(s, (byte)99);
        s = append(s, (byte)98);
        s[0] = 97;
        return fmt.Sprint(len(s), x.H[2], x.H[4], x.H[5]);
    });
    @try("overlapping copy", [GoFunc("main.func42")] (ж<S> x) => copy(x.ᏑH.ΔInlineSlice<byte>()[3..], x.ᏑH.ΔInlineSlice<byte>()[..10]));
    @try("array of a slice", [GoFunc("main.func43")] (ж<S> x) => {
        x.H = (array<byte>)((Hash)new array<byte>(slices.Repeat<slice<byte>, byte>(slice<byte>([7]), 32), 32));
        x.G[1] = (array<float32>)((Row)new array<float32>(x.ᏑG.ΔInlineArray<array5<float32>>().at<array5<float32>>(0).ΔInlineSlice<float32>()[..], 5));
        return default;
    });
    @try("short slice to array", [GoFunc("main.func44")] (ж<S> x) => (Hash)new array<byte>(x.ᏑH.ΔInlineSlice<byte>()[..31], 32));
    @try("negative", [GoFunc("main.func45")] (ж<S> x) => {
        nint i = -1;
        x.H[i] = 1;
        return default;
    });
    @try("nested out of range", [GoFunc("main.func46")] (ж<S> x) => {
        nint i = 5;
        return x.G[1][i];
    });
    @try("slice from the end", [GoFunc("main.func47")] (ж<S> x) => {
        nint i = 33;
        return x.ᏑH.ΔInlineSlice<byte>().slice(i);
    });
    @try("slice wrong order", [GoFunc("main.func48")] (ж<S> x) => {
        nint i = 3;
        return x.ᏑH.ΔInlineSlice<byte>().slice(i, 2);
    });
    @try("bytes of it", [GoFunc("main.func49")] (ж<S> x) => {
        var b = @unsafe.Slice(x.Reinterpret<S, byte>(), /* unsafe.Sizeof(*x) */ (uintptr)192);
        b[1] = 250;
        b[33] = 1;
        return bytes.Count(b, [0]) > 0;
    });
    @try("cast of the row", [GoFunc("main.func50")] (ж<S> x) => {
        var p = @unsafe.Pointer.ToArray<uint64>(@unsafe.Pointer.FromPinnedBox(x.ᏑC.ΔInlineArray<complex128>().at<complex128>(0)), 2);
        return p.ElementRef(1);
    });
    @try("cast of the element", [GoFunc("main.func51")] (ж<S> x) => {
        var p = x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1).Reinterpret<Pt, uint32>();
        p.Value += ((uint32)1 << 16);
        return p.Value;
    });
    @try("cast to bytes", [GoFunc("main.func52")] (ж<S> x) => {
        var p = @unsafe.Pointer.ToArray<byte>(@unsafe.Pointer.FromPinnedBox(x.ᏑG.ΔInlineArray<array5<float32>>().at<array5<float32>>(2).ΔInlineArray<float32>().Reinterpret<array<float32>, Row>()), 20);
        p.ElementRef(4) = 1;
        return p.ElementRef(3);
    });
    @try("offsetof", [GoFunc("main.func53")] (ж<S> x) => {
        var p = @unsafe.Pointer.To<Pt>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), /* unsafe.Offsetof(x.P) */ (uintptr)104 + /* unsafe.Sizeof(x.P[0]) */ (uintptr)4));
        p.X = 60;
        return p == x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1);
    });
    @try("reflect walk", [GoFunc("main.func54")] (ж<S> x) => {
        var v = reflect.ValueOf(x.OrTypedNil()).Elem();
        nint n = 0;
        foreach (var i in range(v.NumField())) {
            var f = v.Field(i); if (f.Kind() == reflect.Array) {
                n += f.Len() * (nint)f.Type().Elem().Size();
            }
        }
        return n;
    });
    @try("reflect elements", [GoFunc("main.func55")] (ж<S> x) => {
        var v = reflect.ValueOf(x.OrTypedNil()).Elem().FieldByName("P");
        foreach (var i in range(v.Len())) {
            v.Index(i).Addr().Interface()._<ж<Pt>>().X = (int16)i;
        }
        return AreEqual(v.Index(1).Addr().Interface(), ((any)(x.ᏑP.ΔInlineArray<Pt>().at<Pt>(1))));
    });
    @try("reflect set inner", [GoFunc("main.func56")] (ж<S> x) => {
        reflect.ValueOf(x.OrTypedNil()).Elem().FieldByName("G").Index(1).Set(reflect.ValueOf(new Row(new float32[]{4F, 4F}.array(5))));
        return default;
    });
    @try("reflect named", [GoFunc("main.func57")] (ж<S> x) => fmt.Sprint(reflect.TypeOf(x.Value).Field(2).Type, reflect.ValueOf(x.OrTypedNil()).Elem().Field(2).Type().Elem(), reflect.TypeOf(x.ᏑG.ΔInlineArray<array5<float32>>().at<array5<float32>>(1).ΔInlineArray<float32>().Reinterpret<array<float32>, Row>()), reflect.TypeOf(x.T.A.ΔCopy())));
    @try("reflect bytes", [GoFunc("main.func58")] (ж<S> x) => {
        var b = reflect.ValueOf(x.OrTypedNil()).Elem().Field(2).Bytes();
        b[0] = 40;
        return len(b);
    });
    @try("reflect convert", [GoFunc("main.func59")] (ж<S> x) => reflect.ValueOf(new Hash(x.H.ΔCopy())).Convert(reflect.TypeOf(ж<array<byte>>.NilBoxOfDims(32L)).Elem()).Interface()._<array<byte>>(32)[1]);
    @try("reflect zero", [GoFunc("main.func60")] (ж<S> x) => fmt.Sprint(reflect.ValueOf(x.OrTypedNil()).Elem().Field(10).IsZero(), reflect.ValueOf(x.OrTypedNil()).Elem().Field(9).IsZero(), AreEqual(reflect.Zero(reflect.TypeOf(new Hash(x.H.ΔCopy()))).Interface(), ((any)new Hash(new byte[32].array())))));
    @try("verbs", [GoFunc("main.func61")] (ж<S> x) => fmt.Sprintf("%x %X %s %q %v %#v %+v"u8, new Hash(x.H.ΔCopy()), x.ᏑH.ΔInlineSlice<byte>()[..2], x.ᏑH.ΔInlineSlice<byte>()[30..], x.ᏑH.ΔInlineSlice<byte>()[1..3], new Row(x.G[0].ΔCopy()), x.ᏑP.ΔInlineSlice<Pt>()[1..], x.T));
    @try("sink", [GoFunc("main.func62")] (ж<S> x) => {
        sink = x.ᏑH.ΔInlineArray<byte>().Reinterpret<array<byte>, Hash>();
        sink._<ж<Hash>>().Value[4] = 0;
        sink = new Hash(x.H.ΔCopy());
        x.H[5] = 0;
        return sink._<Hash>()[5];
    });
    @try("func field", [GoFunc("main.func63")] (ж<S> x) => {
        [GoFunc("main.func63.1")] Row f(ж<Hash> h, Row r) {
            r = r.Clone();
            h.Value[0]++;
            r[0] = h2(ref (h).DerefOrNull());
            return r.Clone();
        }
        return f(x.ᏑH.ΔInlineArray<byte>().Reinterpret<array<byte>, Hash>(), new Row(x.G[0].ΔCopy()));
    });
    @try("defer order", [GoFunc("main.func64")] (ж<S> x) => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func64.1")] (Hash h) => {
            h = h.Clone();
            x.H[1] = (byte)(h[0] + 1);
        }, new Hash(x.H.ΔCopy()), ref ᒐ);
        defer(x.ᏑP.ΔInlineArray<Pt>().at<Pt>(0).Add, (int16)2, ref ᒐ);
        x.H[0] = 70;
        return x.P[0];
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });
    @try("literal with it", [GoFunc("main.func65")] (ж<S> x) => {
        var y = new S(H: x.H, P: new array3<Pt>(default, default, x.P[1]), G: new array3<array5<float32>>((array<float32>)new Row(x.G[2].ΔCopy()), (array<float32>)new Row(x.G[0].ΔCopy())));
        y.H[0] = 1;
        return fmt.Sprint(y.P.ΔCopy(), new Grid(y.G.ΔSelect(static Δe1 => new Row(Δe1.ΔCopy()))), y.H[0]);
    });
    @try("literal of slices", [GoFunc("main.func66")] (ж<S> x) => {
        var y = GoReflect.WithElemDims(new slice<Hash>(3){[0] = new Hash(x.H.ΔCopy()), [2] = new byte[]{1}.array(32)}, 32);
        var z = new Row[]{new Row(x.G[0].ΔCopy()), new float32[]{2F}.array(5)}.array();
        var m = GoReflect.WithMapElemDims(new map<Kind, Hash>{[x.K] = new Hash(x.H.ΔCopy())}, 32);
        x.H[0] = 9;
        return fmt.Sprint(y[0][..2], z, m[3][0]);
    });
}

internal static float32 h2(ref Hash h) { return (float32)h[0]; }

} // end main_package
