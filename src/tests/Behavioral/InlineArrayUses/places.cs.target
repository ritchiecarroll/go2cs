namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 4, Align = 4), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct First {
    [FieldOffset(0)] public float32 F;
}

[global::go.golib.GoInlineLayout(Size = 10, Align = 2), StructLayout(LayoutKind.Explicit, Size = 10)] partial struct Zero_T /*dyn*/ {
    [FieldOffset(0)] public array2<array2<uint16>> A;
    [FieldOffset(8)] public int8 B;
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 8), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct Zero {
    [FieldOffset(0)] public int16 N;
    [FieldOffset(8)] [GoAlignmentCarrier(typeof(array<int64>))] public readonly long Z;
    [FieldOffset(8)] public readonly array2<array<int32>> E;
    [FieldOffset(8)] public array3<First> A;
    [FieldOffset(20)] public Zero_T T;
}

partial struct Zero2 /*Zero*/;

internal static void store<T>(ref T p, T v) { assign(ref p, v); }
internal static void second<A>(ref A a)
    where A : /* ~[4]uint16 */ IArray<uint16>, new()
{ (a)[1] = 71; }
internal static ж<T> same<T>(ж<T> p) { return p; }
public static void Double(this ref First f) { f.F *= 2F; }
internal static Sum made(ref S x) { return new Sum(x.D.ΔCopy()); }
internal static reflect.Value field(ж<S> x, nint i) { return reflect.ValueOf(x.OrTypedNil()).Elem().Field(i); }
internal static void tryZero(@string n, Func<ж<Zero>, any> f) { GoFrame ᒐ = default; try {
    order++;
    defer([GoFunc("tryZero.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(order, n, "panic:", e);
        }
    }, ref ᒐ);
    var z = Ꮡ(new Zero(N: 2, A: new array3<First>(new(1F), new(2F), new(3F))));
    z.T.A[1] = new array2<uint16>(3, 4);
    var r = f(z);
    fmt.Println(order, n, r, "|", z.Value);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object sameˢ = (@string)"same"u8;
private static readonly object otherˢ = (@string)"other"u8;

internal static void places() {
    @try("NewAt of a defined array", [GoFunc("places.func1")] (ж<S> x) => {
        reflect.NewAt(reflect.TypeFor<Sum>(), @unsafe.Pointer.FromPinnedBox(x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>())).Elem().Index(1).SetUint(66);
        return x.D[1];
    });
    @try("NewAt of an array", [GoFunc("places.func2")] (ж<S> x) => {
        reflect.NewAt(reflect.TypeOf(ж<array<uint16>>.NilBoxOfDims(4L)).Elem(), @unsafe.Pointer.FromPinnedBox(x.ᏑU.ΔInlineArray<uint16>())).Elem().Index(1).SetUint(66);
        return x.U[1];
    });
    @try("UnsafeAddr", [GoFunc("places.func3")] (ж<S> x) => {
        var p = @unsafe.Pointer.ToArray<uint16>(field(x, 1).UnsafeAddrPointer(), 4);
        p.ElementRef(2) = 44;
        var d = @unsafe.Pointer.To<Sum>(field(x, 2).UnsafeAddrPointer());
        d.Value[2] = 45;
        return fmt.Sprint(p == x.ᏑU.ΔInlineArray<uint16>(), d == x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>());
    });
    @try("UnsafePointer", [GoFunc("places.func4")] (ж<S> x) => {
        var p = @unsafe.Pointer.ToArrayOf<array<uint8>>(field(x, 4).Addr().UnsafePointer(), 2, 3);
        p.Value[1][1] = 46;
        return p.at<array<uint8>>(1).at<uint8>(2) == x.ᏑQ.ΔInlineArray<array3<uint8>>().at<array3<uint8>>(1).ΔInlineArray<uint8>().at<uint8>(2);
    });
    @try("defined to unnamed pointer", [GoFunc("places.func5")] (ж<S> x) => {
        var p = x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>().Reinterpret<Sum, array<byte>>();
        p.Value[3] = 47;
        var q = p.Reinterpret<array<byte>, Sum>();
        q.Value[4] = 48;
        return q == x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>();
    });
    @try("Addr Convert", [GoFunc("places.func6")] (ж<S> x) => {
        var p = field(x, 2).Addr().Convert(reflect.TypeOf(ж<ж<array<byte>>>.NilBoxOfDims(8L)).Elem()).Interface()._<ж<array<byte>>>(8);
        p.Value[5] = 49;
        return x.D[5];
    });
    @try("Slice Convert", [GoFunc("places.func7")] (ж<S> x) => {
        var p = field(x, 1).Slice(1, 4).Convert(reflect.TypeOf(ж<ж<array<uint16>>>.NilBoxOfDims(2L)).Elem()).Interface()._<ж<array<uint16>>>(2);
        p.Value[1] = 50;
        return x.U[2];
    });
    @try("MakeSlice", [GoFunc("places.func8")] (ж<S> x) => {
        var v = reflect.New(reflect.TypeFor<slice<S>>()).Elem();
        v.Set(reflect.MakeSlice(v.Type(), 1, 1));
        v.Index(0).Set(reflect.ValueOf(x.Value));
        var s = v.Interface()._<slice<S>>();
        s[0].U[0] = 51;
        v.Grow(3);
        v.Index(0).Field(1).Index(1).SetUint(52);
        var evalᴛ1 = v.Index(0);
        var evalᴛ2 = evalᴛ1.Field(1);
        return fmt.Sprint(s[0].U.ΔCopy(), evalᴛ2);
    });
    @try("slice too short", [GoFunc("places.func9")] (ж<S> x) => {
        nint i = 9;
        return x.ᏑD.ΔInlineSlice<byte>().slice(0, i);
    });
    @try("generic store", [GoFunc("places.func10")] (ж<S> x) => {
        store(ref (x.ᏑD.ΔInlineArray<byte>().Reinterpret<array<byte>, Sum>()).DerefOrNull(), new Sum(new byte[]{5}.array(8)));
        store(ref (x.ᏑU.ΔInlineArray<uint16>()).DerefOrNull(), array<uint16>(4, [3, 4]));
        store(ref (x.ᏑF.ΔInlineArray<In>().at<In>(1).ᏑX.ΔInlineArray<int32>()).DerefOrNull(), array<int32>(3, [6]));
        store(ref (x.ᏑD.ΔInlineArray<byte>().at<byte>(1)).DerefOrNull(), (byte)6);
        return same(x.ᏑU.ΔInlineArray<uint16>()) == x.ᏑU.ΔInlineArray<uint16>();
    });
    @try("generic constraint", [GoFunc("places.func11")] (ж<S> x) => {
        second(ref (x.ᏑU.ΔInlineArray<uint16>()).DerefOrNull());
        return default;
    });
    @try("select receive", [GoFunc("places.func12")] (ж<S> x) => {
        var c = new channel<Sum>(1, ChanCargo.Of(null, new nint[] { 8 }));
        c.ᐸꟷ(new Sum(new byte[]{1, 2}.array(8)));
        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out x.D): {
            break;
        }}
        return default;
    });
    @try("switch on it", [GoFunc("places.func13")] (ж<S> x) => {
        switch (new Sum(x.D.ΔCopy())) {
        case var ᴛ when ᴛ == made(ref (fresh()).DerefOrNull()): {
            return sameˢ;
        }}

        return otherˢ;
    });
    fmt.Println(~Ꮡ(new Zero(N: 7)).Reinterpret<Zero, int16>(), /* unsafe.Sizeof(Zero{}) */ (uintptr)32, /* unsafe.Offsetof(Zero{}.A) */ (uintptr)8, /* unsafe.Offsetof(Zero{}.T) */ (uintptr)20);
    tryZero("no elements", [GoFunc("places.func14")] (ж<Zero> z) => {
        var a = z.Z.Clone();
        Zero.ᏑZ(ref z.Value) = new int64[]{}.array();
        return fmt.Sprint(z.Z == a, /* len(z.E) */ (nint)2, z.E == new array2<array<int32>>(), z.Z);
    });
    tryZero("defined struct", [GoFunc("places.func15")] (ж<Zero> z) => {
        var y = (Zero2)(z.Value);
        y.A[0].F = 9F;
        (z.Reinterpret<Zero, Zero2>()).Value.A[1].F = 8F;
        return y.A.ΔCopy();
    });
    tryZero("first field", [GoFunc("places.func16")] (ж<Zero> z) => {
        var p = z.ᏑA.ΔInlineArray<First>().at<First>(2).ᏑF.Reinterpret<float32, First>();
        var q = @unsafe.Pointer.To<First>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(z.ᏑA.ΔInlineArray<First>().at<First>(0)), 8));
        p.F = 5F;
        q.Double();
        return fmt.Sprint(p == q, p == z.ᏑA.ΔInlineArray<First>().at<First>(2), q == z.ᏑA.ΔInlineArray<First>().at<First>(2), new map<ж<First>, nint>{[p] = 1}[q], z.A[2].F);
    });
    tryZero("unnamed struct", [GoFunc("places.func17")] (ж<Zero> z) => {
        var u = z.ᏑT;
        (~u).A[1][1] = 12;
        u.Value.B = 13;
        var t = z.T;
        t.A[0][0] = 14;
        var p = u.of(Zero_T.ᏑA).ΔInlineArray<array2<uint16>>().at<array2<uint16>>(0).ΔInlineArray<uint16>();
        p.Value[1] = 15;
        return fmt.Sprint(t, (~u).A == z.T.A);
    });
}

} // end main_package
