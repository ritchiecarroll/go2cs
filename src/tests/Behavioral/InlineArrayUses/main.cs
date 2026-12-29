namespace go;

using bytes = bytes_package;
using binary = encoding.binary_package;
using hex = encoding.hex_package;
using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using crc32 = hash.crc32_package;
using reflect = reflect_package;
using slices = slices_package;
using sort = sort_package;
using strings = strings_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using encoding;
using go.arrays;
using go.golib;
using hash;
using iter = iter_package;
using sync;
using Δio = io_package;

partial class main_package {

partial struct Sum /*[8]byte*/;

public static @string String(this Sum s) {
    s = s.Clone();

    return hex.EncodeToString(s[..]);
}

public static void Set(this ref Sum s, byte b) { s.Value[0] = b; }

public static Sum With(this Sum s, byte b) {
    s = s.Clone();

    s[1] = b;
    return s.Clone();
}

public static (nint, error) Write(this ref Sum s, slice<byte> p) { return (copy(s.Value[..], p), default); }

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct In {
    [FieldOffset(0)] public array3<int32> X;
    [FieldOffset(12)] public uint8 Y;
}

[global::go.golib.GoInlineLayout(Size = 96, Align = 8), StructLayout(LayoutKind.Explicit, Size = 96)] partial struct S {
    [FieldOffset(0)] public int16 N;
    [FieldOffset(2)] public array4<uint16> U;
    [FieldOffset(10)] [GoInlineArrayNamed<Sum>] public array8<byte> D;
    [FieldOffset(20)] public array2<In> F;
    [FieldOffset(52)] public array2<array3<uint8>> Q;
    [FieldOffset(64)] public array2<uint64> W;
    [FieldOffset(80)] /*embed*/ public In In;
}

partial interface num<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~uint8 | ~uint16 | ~uint64 | ~int32
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal static ж<S> fresh() {
    return Ꮡ(new S(N: 1, U: new array4<uint16>(4, 3, 2, 1), D: new array8<byte>(9, 8, 7), F: new array2<In>(new(new array3<int32>(1, 2, 3), 4), new(new array3<int32>(5, 6, 7), 8)), Q: new array2<array3<uint8>>(new array3<uint8>(1, 2, 3), new array3<uint8>(4, 5, 6)), W: new array2<uint64>(10, 20), In: new In(new array3<int32>(7, 8, 9), 1)));
}

internal static T /*t*/ sum<T>(slice<T> a)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    T t = builtin.GoZero<T>();

    foreach (var (_, v) in range(a)) {
        t += v;
    }
    return t;
}

internal static void ptr4(ref array<uint16> p) {
    p[1] = 77;
    (p)[2]++;
}

internal static /*[4]*/ array<uint16> val4(/*[4]*/ array<uint16> a) {
    a = a.Clone();

    a[0] = 99;
    return a.Clone();
}
internal static (/*[4]*/ array<uint16> u, Sum d, error err) ret(ref S x) { return (x.U.ΔCopy(), new Sum(x.D.ΔCopy()), default); }
internal static /*[2]*/ array<A> dbl<A>(A a) { return array<A>([a.ΔCopy(), a.ΔCopy()]); }

internal static /*[4]*/ array<uint16> vari(params variadic<array<uint16>> aʗp) {
    var a = aʗp.sslice();

    return a[len(a) - 1].Clone();
}

partial interface Setter {
    void Set(byte _);
}

internal static readonly ж<S> Ꮡg = new StaticBox<S>(new S(nil));
internal static ref S g => ref ((StaticBox<S>)Ꮡg).ValueSlot;
internal static nint order;

internal static void @try(@string n, Func<ж<S>, any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            var evalᴛ1 = fmt.Sprint(e);
            var evalᴛ2 = strings.ReplaceAll(evalᴛ1, "\n", " ");
            fmt.Println(order, n, "panic:", evalᴛ2);
        }
    }, ref ᒐ);
    order++;
    var x = fresh();
    var r = f(x);
    fmt.Println(order, n, r, "|", x.N, x.U.ΔCopy(), new Sum(x.D.ΔCopy()), x.F.ΔCopy(), x.Q.ΔSelect(static Δe1 => Δe1.ΔCopy()), x.W.ΔCopy(), x.In);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_y /*dyn*/ {
    public array<uint16> A = new(4);
    public Sum B;
}

internal static void main() {
    fmt.Println(~Ꮡg.Reinterpret<S, int16>(), /* unsafe.Sizeof(g) */ (uintptr)96, /* unsafe.Offsetof(g.F) */ (uintptr)20, /* unsafe.Offsetof(g.In) */ (uintptr)80, /* unsafe.Alignof(g) */ (uintptr)8);
    @try("range value", [GoFunc("main.func1")] (ж<S> x) => {
        nint t = 0;
        foreach (var (i, v) in range(x.U.ΔRangeSnapshot())) {
            x.U[3] = 50;
            t += i * (nint)v;
        }
        return t;
    });
    @try("range pointer", [GoFunc("main.func2")] (ж<S> x) => {
        nint t = 0;
        foreach (var (i, v) in range(x.ᏑU.ΔInlineArray<uint16>().Value)) {
            x.U[3] = 50;
            t += i * (nint)v;
        }
        return t;
    });
    @try("range index", [GoFunc("main.func3")] (ж<S> x) => {
        foreach (var i in range(/* x.U */ 4)) {
            x.U[i] *= 2;
        }
        return /* len(x.U) */ (nint)4;
    });
    @try("range nested", [GoFunc("main.func4")] (ж<S> x) => {
        foreach (var i in range(/* x.Q */ 2)) {
            foreach (var j in range(/* x.Q[i] */ 3)) {
                x.Q[i][j]++;
            }
        }
        return cap(x.ᏑQ.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineSlice<uint8>()[..2]);
    });
    @try("range of structs", [GoFunc("main.func5")] (ж<S> x) => {
        foreach (var (_, vᴛ1) in range(x.F.ΔRangeSnapshot())) {
            var f = vᴛ1;

            f.X[0] = 100;
        }
        foreach (var i in range(/* x.F */ 2)) {
            x.F[i].X[1] = 100;
        }
        return default;
    });
    @try("slice kept", [GoFunc("main.func6")] (ж<S> x) => {
        var s = x.ᏑU.ΔInlineSlice<uint16>()[1..3];
        x.U = new array4<uint16>(6, 6, 6, 6);
        s[0] = 5;
        return s;
    });
    @try("append in place", [GoFunc("main.func7")] (ж<S> x) => {
        var s = append(x.ᏑU.ΔInlineSlice<uint16>()[..1], (uint16)42);
        return s;
    });
    @try("append grows", [GoFunc("main.func8")] (ж<S> x) => {
        var s = append(x.ᏑU.ΔInlineSlice<uint16>()[..], (uint16)42);
        s[0] = 11;
        return s;
    });
    @try("copy", [GoFunc("main.func9")] (ж<S> x) => copy(x.ᏑU.ΔInlineSlice<uint16>()[1..], x.ᏑU.ΔInlineSlice<uint16>()[..]));
    @try("clear", [GoFunc("main.func10")] (ж<S> x) => {
        clear(x.ᏑU.ΔInlineSlice<uint16>()[..2]);
        return default;
    });
    @try("pointer passed", [GoFunc("main.func11")] (ж<S> x) => {
        ptr4(ref (x.ᏑU.ΔInlineArray<uint16>()).DerefOrNull());
        return default;
    });
    @try("value passed", [GoFunc("main.func12")] (ж<S> x) => val4(x.U.ΔCopy()));
    @try("returned", [GoFunc("main.func13")] (ж<S> x) => {
        var (a, b, _) = ret(ref (x).DerefOrNull());
        a[0] = 1;
        b[0] = 1;
        return fmt.Sprint(a.Clone(), b.Clone());
    });
    @try("swap fields", [GoFunc("main.func14")] (ж<S> x) => {
        (x.F[0].X, x.F[1].X) = (x.F[1].X, x.F[0].X);
        return default;
    });
    @try("swap elements", [GoFunc("main.func15")] (ж<S> x) => {
        (x.F[0], x.F[1]) = (x.F[1], x.F[0]);
        return default;
    });
    @try("swap inner", [GoFunc("main.func16")] (ж<S> x) => {
        (x.Q[0], x.Q[1]) = (x.Q[1], x.Q[0]);
        return default;
    });
    @try("method by value", [GoFunc("main.func17")] (ж<S> x) => new Sum(x.D.ΔCopy()).With(5));
    @try("method by pointer", [GoFunc("main.func18")] (ж<S> x) => {
        x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>().Set(5);
        return new Sum(x.D.ΔCopy()).String();
    });
    @try("method value", [GoFunc("main.func19")] (ж<S> x) => {
        var recvʗ1 = new Sum(x.D.ΔCopy()).Clone();
        var f = x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>().Set;
        var h = [GoWrapper("Sum.With-fm")] (byte p1) => recvʗ1.With(p1);
        x.D[2] = 1;
        f(6);
        return h(3);
    });
    @try("method expression", [GoFunc("main.func20")] (ж<S> x) => {
        ((Action<ж<Sum>, byte>)(main_package.Set))(x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>(), 7);
        return ((Func<Sum, byte, Sum>)(main_package.With))(new Sum(x.D.ΔCopy()), 1);
    });
    @try("interface pointer", [GoFunc("main.func21")] (ж<S> x) => {
        Setter s = new SumжSetter(x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>());
        s.Set(12);
        return s._<ж<Sum>>() == x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>();
    });
    @try("interface value", [GoFunc("main.func22")] (ж<S> x) => {
        any a = x.U.ΔCopy();
        x.U[0] = 0;
        return a;
    });
    @try("interface compare", [GoFunc("main.func23")] (ж<S> x) => {
        any a = x.U.ΔCopy(), b = array<uint16>([4, 3, 2, 1]);
        return AreEqual(a, b);
    });
    @try("assert", [GoFunc("main.func24")] (ж<S> x) => {
        any a = new Sum(x.D.ΔCopy());
        var d = a._<Sum>();
        d[0] = 1;
        return fmt.Sprint(d.Clone(), a);
    });
    @try("type switch", [GoFunc("main.func25")] (ж<S> x) => {
        switch (((any)x.U.ΔCopy()).type()) {
        case array<uint16> v when v.Length == 4: {
            v = v.Clone();
            v[0]++;
            return v.Clone();
        }}
        return default;
    });
    @try("map key", [GoFunc("main.func26")] (ж<S> x) => {
        var m = GoReflect.WithMapKeyDims(new map<array<uint16>, nint>{[x.U.ΔCopy()] = 1}, 4);
        x.U[0]++;
        m[x.U.ΔCopy()]++;
        return len(m);
    });
    @try("map value", [GoFunc("main.func27")] (ж<S> x) => {
        var m = GoReflect.WithMapElemDims(new map<nint, Sum>{[1] = new Sum(x.D.ΔCopy())}, 8);
        x.D[0]++;
        x.D = (array<byte>)m[1];
        return m;
    });
    @try("map of S", [GoFunc("main.func28")] (ж<S> x) => {
        var m = new map<S, nint>{[x.Value] = 1};
        return m[fresh().Value];
    });
    @try("compare S", [GoFunc("main.func29")] (ж<S> x) => {
        var evalᴛ1 = fresh();
        var a = x.Value == evalᴛ1.Value;
        x.Q[1][2]++;
        var evalᴛ2 = fresh();
        return fmt.Sprint(a, x.Value == evalᴛ2.Value);
    });
    @try("compare fields", [GoFunc("main.func30")] (ж<S> x) => {
        var evalᴛ3 = fresh();
        var evalᴛ4 = x.U == evalᴛ3.U;
        var evalᴛ5 = fresh();
        return fmt.Sprint(evalᴛ4, x.F == evalᴛ5.F, x.Q[0] != x.Q[1], x.In == x.F[0]);
    });
    @try("copy of S", [GoFunc("main.func31")] (ж<S> x) => {
        var y = x.Value;
        (y.U[0], y.Q[1][1], y.F[1].X[2]) = (0, 0, 0);
        return y.U.ΔCopy();
    });
    @try("S in a slice", [GoFunc("main.func32")] (ж<S> x) => {
        var s = slice<S>([x.Value, x.Value]);
        s[1].U[1] = 0;
        s = append(s, s[1]);
        s[2].U[2] = 0;
        return fmt.Sprint(s[0].U.ΔCopy(), s[1].U.ΔCopy(), s[2].U.ΔCopy());
    });
    @try("S in an array", [GoFunc("main.func33")] (ж<S> x) => {
        var s = array<S>([x.Value, x.Value]);
        var t = s.Clone();
        t[1].Q[1][0] = 0;
        return s[1].Q.ΔSelect(static Δe1 => Δe1.ΔCopy());
    });
    @try("channel", [GoFunc("main.func34")] (ж<S> x) => {
        var c = new channel<array<uint16>>(1, ChanCargo.Of(null, new nint[] { 4 }));
        c.ᐸꟷ(x.U.ΔCopy());
        x.U[0] = 0;
        return ᐸꟷ(c);
    });
    @try("channel into field", [GoFunc("main.func35")] (ж<S> x) => {
        var c = new channel<array<uint16>>(1, ChanCargo.Of(null, new nint[] { 4 }));
        c.ᐸꟷ(array<uint16>(4, [1]));
        x.U = ᐸꟷ(c);
        return default;
    });
    @try("channel of S", [GoFunc("main.func36")] (ж<S> x) => {
        var c = new channel<S>(1);
        c.ᐸꟷ(x.Value);
        x.U[0] = 0;
        var y = ᐸꟷ(c);
        return y.U.ΔCopy();
    });
    @try("closure", [GoFunc("main.func37")] (ж<S> x) => {
        [GoFunc("main.func37.1")] void f() {
            x.U[0]++;
            x.In.X[1]++;
        }
        f();
        f();
        return default;
    });
    @try("closure of a copy", [GoFunc("main.func38")] (ж<S> x) => {
        ref var u = ref heap<array<uint16>>(x.U.ΔCopy(), out var Ꮡu);
        [GoFunc("main.func38.1")] void f() {
            Ꮡu.Value[0]++;
        }
        f();
        return Ꮡu.Value.Clone();
    });
    @try("defer value", [GoFunc("main.func39")] (ж<S> x) => { any r = default; GoFrame ᒐ = default; try {
        defer([GoFunc("main.func39.1")] ([GoArrayDims(4)] array<uint16> u) => {
            u = u.Clone();
            r = u.Clone();
        }, x.U.ΔCopy(), ref ᒐ);
        x.U[0] = 0;
        r = default; goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return r; });
    @try("goroutine", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func40")] (ж<S> x) => {
        var d = new channel<nint>(0);
        var dʗ1 = d;
        goǃ([GoFunc("main.func40.1")] ([GoArrayDims(4)] ж<array<uint16>> p) => {
            p.Value[3] = 9;
            close(dʗ1);
        }, x.ᏑU.ΔInlineArray<uint16>());
        ᐸꟷ(d);
        return default;
    });
    @try("promoted", [GoFunc("main.func41")] (ж<S> x) => {
        x.X[0] = 1;
        var p = x.of(S.ᏑX).ΔInlineArray<int32>();
        p.Value[1] = 2;
        x.In = new In(X: x.X);
        return p.OrTypedNil(3L);
    });
    @try("generic value", [GoFunc("main.func42")] (ж<S> x) => {
        var a = dbl(x.U.ΔCopy());
        a[0][0] = 0;
        return a.Clone();
    });
    @try("generic slice", [GoFunc("main.func43")] (ж<S> x) => fmt.Sprint(sum(x.ᏑU.ΔInlineSlice<uint16>()[..]), sum(x.ᏑQ.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineSlice<uint8>()[..]), sum(x.ᏑW.ΔInlineSlice<uint64>()[..]), sum(x.ᏑF.ΔInlineArray<In>().at<In>(0).ᏑX.ΔInlineSlice<int32>()[..])));
    @try("variadic", [GoFunc("main.func44")] (ж<S> x) => vari(x.U.ΔCopy(), new uint16[]{}.array(4), x.U.ΔCopy()));
    @try("sort", [GoFunc("main.func45")] (ж<S> x) => {
        slices.Sort<slice<uint16>, uint16>(x.ᏑU.ΔInlineSlice<uint16>()[..]);
        sort.Slice(x.ᏑW.ΔInlineSlice<uint64>()[..], [GoFunc("main.func45.1")] (nint i, nint j) => x.W[i] > x.W[j]);
        return default;
    });
    @try("slices", [GoFunc("main.func46")] (ж<S> x) => {
        slices.Reverse<slice<uint16>, uint16>(x.ᏑU.ΔInlineSlice<uint16>()[..]);
        return fmt.Sprint(slices.Index(x.ᏑU.ΔInlineSlice<uint16>()[..], (uint16)3), slices.Max<slice<uint16>, uint16>(x.ᏑU.ΔInlineSlice<uint16>()[..]), slices.Clone<slice<uint16>, uint16>(x.ᏑU.ΔInlineSlice<uint16>()[1..]));
    });
    @try("bytes", [GoFunc("main.func47")] (ж<S> x) => fmt.Sprint(bytes.Equal(x.ᏑD.ΔInlineSlice<byte>()[..3], [9, 8, 7]), bytes.IndexByte(x.ᏑD.ΔInlineSlice<byte>()[..], 7), crc32.ChecksumIEEE(x.ᏑD.ΔInlineSlice<byte>()[..])));
    @try("hex", [GoFunc("main.func48")] (ж<S> x) => {
        var (n, err) = hex.Decode(x.ᏑD.ΔInlineSlice<byte>()[..], slice<byte>("0102ff"u8));
        return fmt.Sprint(n, err);
    });
    @try("binary put", [GoFunc("main.func49")] (ж<S> x) => {
        binary.BigEndian.PutUint32(x.ᏑD.ΔInlineSlice<byte>()[2..], 0x01020304);
        return binary.LittleEndian.Uint64(x.ᏑD.ΔInlineSlice<byte>()[..]);
    });
    @try("binary read", [GoFunc("main.func50")] (ж<S> x) => binary.Read(new bytes_ReaderжReader(bytes.NewReader([1, 0, 2, 0, 3, 0, 4, 0])), binary.LittleEndian, x.ᏑU.ΔInlineArray<uint16>()));
    @try("binary write S", [GoFunc("main.func51")] (ж<S> x) => {
        ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
        var err = binary.Write(new bytes_BufferжWriter(Ꮡb), binary.LittleEndian, x.OrTypedNil());
        return fmt.Sprint(b.Bytes(), err);
    });
    @try("binary read S", [GoFunc("main.func52")] (ж<S> x) => binary.Read(new bytes_ReaderжReader(bytes.NewReader(new slice<byte>(binary.Size(x.Value)))), binary.LittleEndian, x.OrTypedNil()));
    @try("json", [GoFunc("main.func53")] (ж<S> x) => {
        var (b, err) = json.Marshal(x.OrTypedNil());
        return fmt.Sprint((@string)b, err);
    });
    @try("json into", [GoFunc("main.func54")] (ж<S> x) => json.Unmarshal(slice<byte>(@"{""U"":[7,7],""F"":[{""X"":[1]}],""Q"":[[9]],""X"":[3,3]}"u8), x.OrTypedNil()));
    @try("Fscan", [GoFunc("main.func55")] (ж<S> x) => {
        var (n, err) = fmt.Sscan("5 6", x.ᏑU.ΔInlineArray<uint16>().at<uint16>(0), x.ᏑF.ΔInlineArray<In>().at<In>(1).ᏑX.ΔInlineArray<int32>().at<int32>(2));
        return fmt.Sprint(n, err);
    });
    @try("verbs", [GoFunc("main.func56")] (ж<S> x) => fmt.Sprintf("%v %+v %#v %x %d %T"u8, x.F.ΔCopy(), x.F[0], x.U.ΔCopy(), x.ᏑD.ΔInlineSlice<byte>()[..], x.Q.ΔSelect(static Δe1 => Δe1.ΔCopy()), x.W.ΔCopy()));
    @try("print S", [GoFunc("main.func57")] (ж<S> x) => fmt.Sprintf("%+v %#v"u8, x.Value, x.Q.ΔSelect(static Δe1 => Δe1.ΔCopy())));
    @try("atomic", [GoFunc("main.func58")] (ж<S> x) => atomic.AddUint64(x.ᏑW.ΔInlineArray<uint64>().at<uint64>(1), 5));
    @try("atomic swap", [GoFunc("main.func59")] (ж<S> x) => atomic.CompareAndSwapInt32(x.ᏑF.ΔInlineArray<In>().at<In>(1).ᏑX.ΔInlineArray<int32>().at<int32>(0), 5, 55));
    @try("op assign", [GoFunc("main.func60")] (ж<S> x) => {
        x.U[1] <<= 2;
        x.Q[1][0] |= (uint8)(8);
        x.F[0].X[2]--;
        x.W[0] ^= (uint64)(3);
        return default;
    });
    @try("index panic", [GoFunc("main.func61")] (ж<S> x) => {
        nint i = 4;
        return x.U[i];
    });
    @try("slice panic", [GoFunc("main.func62")] (ж<S> x) => {
        nint i = 5;
        return x.ᏑU.ΔInlineSlice<uint16>().slice(0, i);
    });
    @try("nil pointer", [GoFunc("main.func63")] (ж<S> x) => {
        ж<S> p = default;
        return p.U[1];
    });
    @try("nil pointer len", [GoFunc("main.func64")] (ж<S> x) => {
        ж<S> p = default;
        return /* len(p.U) */ (nint)4;
    });
    @try("nil pointer to array", [GoFunc("main.func65")] (ж<S> x) => {
        ж<array<uint16>> p = ж<array<uint16>>.NilBoxOfDims(4L);
        foreach (var i in range(p, 4)) {
            x.N += (int16)i;
        }
        return p == nil;
    });
    @try("slice to array", [GoFunc("main.func66")] (ж<S> x) => {
        var a = new array<uint16>(x.ᏑU.ΔInlineSlice<uint16>()[1..], 2);
        a[0] = 0;
        var p = Ꮡ(array<uint16>.Alias(x.ᏑU.ΔInlineSlice<uint16>()[2..], 2));
        p.Value[0] = 88;
        return a.Clone();
    });
    @try("unsafe slice", [GoFunc("main.func67")] (ж<S> x) => {
        var s = @unsafe.Slice(x.ᏑU.ΔInlineArray<uint16>().at<uint16>(0), 4);
        s[1] = 31;
        var b = @unsafe.Slice(x.ᏑU.ΔInlineArray<uint16>().Reinterpret<array<uint16>, byte>(), 8);
        b[0] = 255;
        return b;
    });
    @try("unsafe string", [GoFunc("main.func68")] (ж<S> x) => {
        copy(x.ᏑD.ΔInlineSlice<byte>()[..], "abc"u8);
        return @unsafe.String(x.ᏑD.ΔInlineArray<byte>().at<byte>(0), 3);
    });
    @try("string", [GoFunc("main.func69")] (ж<S> x) => {
        copy(x.ᏑD.ΔInlineSlice<byte>()[..], "xyz"u8);
        return ((sstring)(x.ᏑD.ΔInlineSlice<byte>()[..3])) + ((sstring)appendꓸꓸꓸ(slice<byte>([(byte)'-']), x.ᏑD.ΔInlineSlice<byte>()[1..3]));
    });
    @try("reflect set", [GoFunc("main.func70")] (ж<S> x) => {
        reflect.ValueOf(x.OrTypedNil()).Elem().FieldByName("U").Set(reflect.ValueOf(array<uint16>(4, [1, 1])));
        return default;
    });
    @try("reflect set index", [GoFunc("main.func71")] (ж<S> x) => {
        reflect.ValueOf(x.OrTypedNil()).Elem().Field(3).Index(1).Field(0).Index(2).SetInt(70);
        return default;
    });
    @try("reflect copy", [GoFunc("main.func72")] (ж<S> x) => reflect.Copy(reflect.ValueOf(x.OrTypedNil()).Elem().Field(1), reflect.ValueOf(slice<uint16>([5, 5]))));
    @try("reflect slice", [GoFunc("main.func73")] (ж<S> x) => {
        var v = reflect.ValueOf(x.OrTypedNil()).Elem().Field(1).Slice(1, 3);
        v.Index(0).SetUint(60);
        return v;
    });
    @try("reflect zero", [GoFunc("main.func74")] (ж<S> x) => {
        reflect.ValueOf(x.OrTypedNil()).Elem().Field(4).SetZero();
        return reflect.ValueOf(x.Value).Field(4).IsZero();
    });
    @try("reflect swapper", [GoFunc("main.func75")] (ж<S> x) => {
        reflect.Swapper(x.ᏑF.ΔInlineSlice<In>()[..])(0, 1);
        return default;
    });
    @try("reflect equal", [GoFunc("main.func76")] (ж<S> x) => fmt.Sprint(reflect.DeepEqual(x.OrTypedNil(), fresh().OrTypedNil()), reflect.ValueOf(x.U.ΔCopy()).Equal(reflect.ValueOf(fresh().U.ΔCopy()))));
    @try("reflect call", [GoFunc("main.func77")] (ж<S> x) => reflect.ValueOf(val4).Call(slice<reflect.Value>([reflect.ValueOf(x.OrTypedNil()).Elem().Field(1)]))[0]);
    @try("reflect method", [GoFunc("main.func78")] (ж<S> x) => {
        reflect.ValueOf(x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>()).MethodByName("Set").Call(slice<reflect.Value>([reflect.ValueOf((byte)3)]));
        return reflect.ValueOf(x.OrTypedNil()).Elem().Field(2).Addr().MethodByName("String").Call(default)[0];
    });
    @try("reflect interface", [GoFunc("main.func79")] (ж<S> x) => {
        var a = reflect.ValueOf(x.OrTypedNil()).Elem().Field(1).Interface()._<array<uint16>>(4);
        a[0] = 0;
        return a.Clone();
    });
    @try("reflect new", [GoFunc("main.func80")] (ж<S> x) => {
        var p = reflect.New(reflect.TypeOf(x.Value));
        p.Elem().Set(reflect.ValueOf(x.Value));
        var y = p.Interface()._<ж<S>>();
        y.U[0] = 0;
        return y.U.ΔCopy();
    });
    @try("reflect seq", [GoFunc("main.func81")] (ж<S> x) => {
        nint t = 0;
        // for i, v := range reflect.ValueOf(x).Elem().Field(1).Seq2()
        var seqᴛ1 = reflect.ValueOf(x.OrTypedNil()).Elem().Field(1).Seq2();
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("main.func81-range1")] (reflect.Value i, reflect.Value v) => {
            rangeᴛ1.Enter();
            var evalᴛ6 = i.Int();
            var evalᴛ7 = v.Uint();
            t += (nint)evalᴛ6 * (nint)evalᴛ7;
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        return t;
    });
    @try("io.Writer", [GoFunc("main.func82")] (ж<S> x) => {
        fmt.Fprintf(new SumжWriter(x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>()), "%s"u8, "hello");
        return default;
    });
    @try("error in field", [GoFunc("main.func83")] (ж<S> x) => errors.Join(fmt.Errorf("%v"u8, x.U.ΔCopy())));
    @try("anonymous", [GoFunc("main.func84")] (ж<S> x) => {
        ref var y = ref heap<main_y>(new main_y(x.U.ΔCopy(), new Sum(x.D.ΔCopy())), out var Ꮡy);
        y.A[0] = 0;
        x.D = (array<byte>)y.B;
        var z = Ꮡy;
        z.Value.B[0] = 0;
        return fmt.Sprint(y.ΔClone());
    });
    @try("conversion", [GoFunc("main.func85")] (ж<S> x) => {
        var b = (array<byte>)new Sum(x.D.ΔCopy());
        b[0] = 0;
        x.D = (array<byte>)((Sum)b);
        var p = x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>().Reinterpret<Sum, array<byte>>();
        p.Value[7] = 7;
        return b.Clone();
    });
    @try("global", [GoFunc("main.func86")] (ж<S> x) => {
        g = x.Value;
        g.U[0] = 0;
        var p = Ꮡg.ᏑF.ΔInlineArray<In>().at<In>(1).ᏑX.ΔInlineArray<int32>();
        p.Value[0] = 33;
        x.F = g.F;
        return g.U.ΔCopy();
    });
    @try("shadowed copy", [GoFunc("main.func87")] (ж<S> x) => {
        var u = x.U.ΔCopy();
        u[0]++;
        {
            var uΔ1 = u.Clone();
            uΔ1[0]++;
            x.U = uΔ1;
        }
        return u.Clone();
    });
    @try("evaluation order", [GoFunc("main.func88")] (ж<S> x) => {
        nint i = 0;
        (i, x.U[i]) = (2, 40);
        (x.U[i], x.U[0]) = (x.U[0], x.U[i]);
        return i;
    });
    places();
}

} // end main_package
