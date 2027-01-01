global using alias = go.slice<int>;

namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct units /*[]uint16*/;
partial struct bytesT /*[]byte*/;

partial struct name /*@string*/;
partial struct size /*num:nint*/;
partial struct usize /*num:uint8*/;
partial struct ptrB /*ж<byte>*/;
partial struct ints /*[]nint*/;
partial struct deep /*ints*/;
partial struct rec {
    internal nint a, b;
}
partial struct recs /*[]rec*/;
partial struct gen<T> /*[]T*/;

internal static ж<E> data<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return @unsafe.SliceData(new slice<E>(s)); }
internal static ж<byte> str<S>(S s)
    where S : /* ~string */ IByteSeq<S, byte>, IAdditionOperators<S, S, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
{ return @unsafe.StringData(s.ToGoString()); }
internal static slice<T> sl<T, N>(ж<T> p, N n)
    where N : /* ~int | ~uint8 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    return @unsafe.Slice(p, (nint)builtin.ConvertToUInt64<N>(n));
}

internal static slice<E> slp<P, E>(P p, nint n)
    where P : /* ~*E */ ICorePointer<P, E>
{ return @unsafe.Slice(p?.Box, n); }
internal static byte off<N>(@unsafe.Pointer p, N n)
    where N : /* ~int8 | ~uint64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return ~@unsafe.Pointer.To<byte>(@unsafe.Add(p, (nint)builtin.ConvertToUInt64<N>(n))); }
internal static @string st<N>(ж<byte> p, N n)
    where N : /* ~int64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return @unsafe.String(p, (nint)builtin.ConvertToUInt64<N>(n)); }

partial struct word /*num:uintptr*/;
partial struct uptr /*global::go.unsafe_package.Pointer*/;
partial struct dur /*num:int64*/;

internal static size two => 2;

internal static void refused(Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("refused.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static units get() { return new units(new uint16[]{7, 8}.slice()); }

partial struct holder {
    internal units u;
    internal size n;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string worldˢ = "world"u8;

internal static void named() {
    var d = new units(new uint16[]{1, 2, 3}.slice());
    var p = @unsafe.SliceData((slice<uint16>)(d));
    fmt.Println(p.Value, p == Ꮡ(d, 0));
    p.Value = 9;
    fmt.Println(d);
    var evalᴛ1 = d[1..];
    var evalᴛ2 = get();
    fmt.Println(@unsafe.SliceData((slice<uint16>)(evalᴛ1)).Value, @unsafe.SliceData((slice<uint16>)(evalᴛ2)).Value, @unsafe.SliceData((slice<uint16>)(new units(new uint16[]{4}.slice()))).Value);
    fmt.Println(@unsafe.SliceData((slice<nint>)(new deep(new nint[]{5}.slice()))).Value, @unsafe.SliceData(slice<int32>([6])).Value, @unsafe.SliceData((slice<rec>)(new recs(new rec[]{new(1, 2)}.slice()))).b);
    var evalᴛ3 = data<units, uint16>(d);
    var evalᴛ4 = data<slice<nint>, nint>(slice<nint>([3]));
    fmt.Println(@unsafe.SliceData((slice<@string>)(new gen<@string>(new @string[]{"g"}.slice()))).Value, evalᴛ3.Value, evalᴛ4.Value);
    ref var h = ref heap<holder>(new holder(u: d, n: 2), out var Ꮡh);
    var hp = Ꮡh;
    fmt.Println(@unsafe.SliceData((slice<uint16>)(h.u)).Value, @unsafe.SliceData((slice<uint16>)(hp.u)).Value);
    units none = default;
    fmt.Println(@unsafe.SliceData((slice<uint16>)(none)) == nil);
    @unsafe.Pointer vp = @unsafe.Pointer.FromPinnedBox(@unsafe.SliceData((slice<uint16>)(d)));
    fmt.Println(~@unsafe.Pointer.To<uint16>(vp));

    var b = (bytesT)slice<byte>((@string)"hello"u8);
    fmt.Println(@unsafe.String(@unsafe.SliceData((slice<byte>)(b)), len(b)));
    fmt.Println(@unsafe.String(@unsafe.SliceData((slice<byte>)(b)), (nint)((size)3)), @unsafe.String(Ꮡ(b, 0), (uint8)((usize)4)));
    ptrB q = Ꮡ(b, 1);
    fmt.Println(@unsafe.String((ж<byte>)(q), 2), len(@unsafe.Slice((ж<byte>)(q), 3)));

    name s = (name)(@string)worldˢ;
    var evalᴛ5 = str(s);
    fmt.Println(@unsafe.StringData((@string)s).Value, evalᴛ5.Value);

    fmt.Println(@unsafe.Slice(Ꮡ(d, 0), (nint)((size)2)), @unsafe.Slice(Ꮡ(d, 0), (uint8)((usize)3)), @unsafe.Slice(p, (nint)(h.n)), @unsafe.Slice(p, 2));
    fmt.Println(sl(Ꮡ(d, 0), (size)2), sl(Ꮡ(d, 0), (usize)1));
    uptr up = (uptr)@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
    fmt.Println(off(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 2)), (int8)(-1)), off(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), (uint64)4), st(Ꮡ(b, 0), (dur)2));
    fmt.Println(@unsafe.Slice(Ꮡ(b, 0), (uintptr)((word)3)), @unsafe.String(Ꮡ(b, 0), (uintptr)((word)2)), ~@unsafe.Pointer.To<byte>(@unsafe.Add((@unsafe.Pointer)up, (uintptr)((word)1))), @unsafe.Slice(Ꮡ(b, 0), (nint)(two)));
    fmt.Println(slp<ptrB, byte>(q, 2), len(@unsafe.Slice((ж<byte>)(q), (nint)(two))));
    var bʗ1 = b;
    refused([GoFunc("named.func1")] () => {
        _ = @unsafe.Slice(Ꮡ(bʗ1, 0), (nint)(Ꮡh.Value.n - 9));
    });
    var bʗ2 = b;
    refused([GoFunc("named.func2")] () => {
        _ = @unsafe.String(Ꮡ(bʗ2, 0), (nint)(Ꮡh.Value.n - 9));
    });
    var dʗ1 = d;
    refused([GoFunc("named.func3")] () => {
        _ = sl(Ꮡ(dʗ1, 0), Ꮡh.Value.n - 9);
    });
    var bʗ3 = b;
    refused([GoFunc("named.func4")] () => {
        _ = st(Ꮡ(bʗ3, 0), (dur)(-1));
    });
    var u = (units)@unsafe.Slice(@unsafe.SliceData((slice<uint16>)(d)), len(d));
    u[2] = 77;
    fmt.Println(d, ~@unsafe.Pointer.To<uint16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(p), (nint)((size)4))));
}

} // end main_package
