namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct idx /*num:uint64*/;
partial struct off /*num:int64*/;

internal static partial void @try(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(what, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static slice<nint> gen<T>(slice<nint> s, T h)
    where T : /* ~uint64 | ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return s.slice(0, global::go.golib.SliceBound.Of(h)); }

partial struct names /*[]nint*/;
partial struct grid /*[4]nint*/;
partial struct text /*@string*/;
partial struct board /*grid*/;

partial struct rec {
    internal nint n;
    internal array<byte> b = new(4);
}

internal static nint seq<S, T>(S s, T lo, T hi)
    where S : /* ~[]byte | ~string */ IByteSeq<S, byte>, new()
    where T : /* uint64 | uintptr */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return len(s.slice(global::go.golib.SliceBound.Of(lo), global::go.golib.SliceBound.Of(hi))); }

internal static S arr<E, S>(S s, uint64 hi)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return builtin.subslice<S, E>(s, 0, hi); }

internal static S arr3<E, S>(S s, uintptr lo, uint64 max)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return builtin.subslice3<S, E>(s, lo, 2, max); }

internal static slice<S> arrOf<E, S>(S s, idx lo, off hi)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return [builtin.subslice<S, E>(s, (uint64)(lo)), builtin.subslice<S, E>(s, 0, (nint)(hi)), builtin.subslice<S, E>(s, (uint64)(lo), (nint)(hi)), builtin.subslice3<S, E>(s, (uint64)(lo), 2, (nint)(hi))]; }

internal static slice<S> arrInt<E, S, N>(S s, int64 a, uint32 b, N c)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where N : /* ~int64 | ~uint64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    return [builtin.subslice<S, E>(s, (nint)(a)), builtin.subslice<S, E>(s, 0, (nint)(b)), builtin.subslice<S, E>(s, global::go.golib.SliceBound.Of(c))];
}

internal static slice<nint> ptr<P>(P p, nuint hi)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{ return p.Value.slice(0, hi); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string helloˢ = "hello"u8;
private static readonly @string abcˢ = "abc"u8;
private static readonly @string abcdˢ = "abcd"u8;

internal static partial void main() { GoFrame ᒐ = default; try {
    uint64 h = 9223372036854775813UL;
    uint64 g = (uint64)(4294967296L + 1);
    nuint u = unchecked((nuint)(9223372036854775813UL));
    uintptr p = unchecked((nuint)(9223372036854775815UL));
    idx i = 9223372036854775813UL;
    int64 n = -3;
    int8 i8 = -1;
    var s = new slice<nint>(3);
    ref var a = ref heap<array<nint>>(new nint[]{}.array(4), out var Ꮡa);
    var pa = Ꮡa;
    @string str = "abc";
    var sʗ1 = s;
    @try("s[:h]", [GoFunc("main.func1")] () => {
        _ = sʗ1.slice(0, h);
    });
    var sʗ2 = s;
    @try("s[h:]", [GoFunc("main.func2")] () => {
        _ = sʗ2.slice(h);
    });
    var sʗ3 = s;
    @try("s[h:h]", [GoFunc("main.func3")] () => {
        _ = sʗ3.slice(h, h);
    });
    var sʗ4 = s;
    @try("s[0:1:h]", [GoFunc("main.func4")] () => {
        _ = sʗ4.slice(0, 1, h);
    });
    var sʗ5 = s;
    @try("s[0:h:h]", [GoFunc("main.func5")] () => {
        _ = sʗ5.slice(0, h, h);
    });
    var sʗ6 = s;
    @try("s[h:1:2]", [GoFunc("main.func6")] () => {
        _ = sʗ6.slice(h, 1, 2);
    });
    var sʗ7 = s;
    @try("s[0:h:2]", [GoFunc("main.func7")] () => {
        _ = sʗ7.slice(0, h, 2);
    });
    var sʗ8 = s;
    @try("s[:g]", [GoFunc("main.func8")] () => {
        _ = sʗ8.slice(0, g);
    });
    var sʗ9 = s;
    @try("s[g:]", [GoFunc("main.func9")] () => {
        _ = sʗ9.slice(g);
    });
    var sʗ10 = s;
    @try("s[:u]", [GoFunc("main.func10")] () => {
        _ = sʗ10.slice(0, u);
    });
    var sʗ11 = s;
    @try("s[:p]", [GoFunc("main.func11")] () => {
        _ = sʗ11.slice(0, p);
    });
    var sʗ12 = s;
    @try("s[:i]", [GoFunc("main.func12")] () => {
        _ = sʗ12.slice(0, (uint64)(i));
    });
    var sʗ13 = s;
    @try("s[n:]", [GoFunc("main.func13")] () => {
        _ = sʗ13.slice((nint)(n));
    });
    var sʗ14 = s;
    @try("s[:i8]", [GoFunc("main.func14")] () => {
        _ = sʗ14.slice(0, i8);
    });
    @try("a[:h]", [GoFunc("main.func15")] () => {
        _ = Ꮡa.Value.slice(0, h);
    });
    @try("a[h:]", [GoFunc("main.func16")] () => {
        _ = Ꮡa.Value.slice(h);
    });
    @try("a[0:1:h]", [GoFunc("main.func17")] () => {
        _ = Ꮡa.Value.slice(0, 1, h);
    });
    var paʗ1 = pa;
    @try("pa[:h]", [GoFunc("main.func18")] () => {
        _ = paʗ1.slice(0, h);
    });
    var paʗ2 = pa;
    @try("pa[h:]", [GoFunc("main.func19")] () => {
        _ = paʗ2.slice(h);
    });
    @try("str[:h]", [GoFunc("main.func20")] () => {
        _ = str.slice(0, h);
    });
    @try("str[h:]", [GoFunc("main.func21")] () => {
        _ = str.slice(h);
    });
    @try(@"""abc""[h:]", [GoFunc("main.func22")] () => {
        _ = "abc"u8.slice(h);
    });
    @try("str[g:]", [GoFunc("main.func23")] () => {
        _ = str.slice(g);
    });
    var sʗ15 = s;
    @try("gen", [GoFunc("main.func24")] () => {
        _ = gen(sʗ15, h);
    });
    var sʗ16 = s;
    @try("ok", [GoFunc("main.func25")] () => {
        fmt.Println(sʗ16[(int)((uint64)1)..(int)((uint8)2)], str[(int)((uint32)1)..], Ꮡa.Value[..(int)((uint16)2)]);
    });
    var nn = new names(new nint[]{1, 2, 3}.slice());
    ref var g4 = ref heap<grid>(out var Ꮡg4);
    g4 = new grid(new nint[]{1, 2, 3, 4}.array());
    text tx = (text)(@string)helloˢ;
    ref var vw = ref heap<board>(out var Ꮡvw);
    vw = new board(new nint[]{5, 6, 7, 8}.array());
    var pg = Ꮡg4;
    var nn3 = nn.slice(0, 2, (nint)((uint64)3));
    fmt.Printf("%T %v %d\n"u8, nn3, nn3, cap(nn3));
    var nnʗ1 = nn;
    @try("named slice", [GoFunc("main.func26")] () => {
        _ = nnʗ1.slice(0, h);
    });
    var nnʗ2 = nn;
    @try("named slice 3", [GoFunc("main.func27")] () => {
        _ = nnʗ2.slice(1, 2, h);
    });
    var nnʗ3 = nn;
    @try("named slice lo", [GoFunc("main.func28")] () => {
        _ = nnʗ3.slice(u);
    });
    @try("named array", [GoFunc("main.func29")] () => {
        _ = Ꮡg4.Value.slice(0, u);
    });
    @try("named array 3", [GoFunc("main.func30")] () => {
        _ = Ꮡg4.Value.slice(p, 1, 2);
    });
    var pgʗ1 = pg;
    @try("named array pointer", [GoFunc("main.func31")] () => {
        _ = pgʗ1.Value.slice(h);
    });
    @try("named string", [GoFunc("main.func32")] () => {
        _ = tx.slice(0, h);
    });
    @try("named string lo", [GoFunc("main.func33")] () => {
        _ = tx.slice(h);
    });
    var vwʗ1 = vw;
    @try("board", [GoFunc("main.func34")] () => {
        _ = vwʗ1.slice(h, h);
    });
    @try("seq bytes", [GoFunc("main.func35")] () => {
        _ = seq(slice<byte>("abc"u8), (uint64)0, h);
    });
    @try("seq bytes lo", [GoFunc("main.func36")] () => {
        _ = seq(slice<byte>("abc"u8), h, (uint64)2);
    });
    @try("seq string", [GoFunc("main.func37")] () => {
        _ = seq(abcˢ, p, p);
    });
    @try("seq ok", [GoFunc("main.func38")] () => {
        fmt.Println(seq(abcdˢ, (uint64)1, (uint64)3));
    });
    var nnʗ4 = nn;
    @try("arr", [GoFunc("main.func39")] () => {
        _ = arr<nint, names>(nnʗ4, h);
    });
    var nnʗ5 = nn;
    @try("arr ok", [GoFunc("main.func40")] () => {
        var x = arr<nint, names>(nnʗ5, 2);
        x[0] = 9;
        fmt.Printf("%T %v %v\n"u8, x, x, nnʗ5);
    });
    var nnʗ6 = nn;
    @try("arr lo", [GoFunc("main.func41")] () => {
        _ = arr3<nint, names>(nnʗ6, p, 3);
    });
    var nnʗ7 = nn;
    @try("arr max", [GoFunc("main.func42")] () => {
        _ = arr3<nint, names>(nnʗ7, 1, h);
    });
    var nnʗ8 = nn;
    @try("arr3 ok", [GoFunc("main.func43")] () => {
        var x = arr3<nint, names>(nnʗ8, 1, 2);
        fmt.Println(x, cap(x));
    });
    var nnʗ9 = nn;
    @try("arr defined", [GoFunc("main.func44")] () => {
        fmt.Println(arrOf<nint, names>(nnʗ9, 1, 3));
    });
    var nnʗ10 = nn;
    @try("arr defined lo", [GoFunc("main.func45")] () => {
        arrOf<nint, names>(nnʗ10, i, 3);
    });
    var nnʗ11 = nn;
    @try("arr defined hi", [GoFunc("main.func46")] () => {
        arrOf<nint, names>(nnʗ11, 1, (off)n);
    });
    var nnʗ12 = nn;
    @try("arr integers", [GoFunc("main.func47")] () => {
        fmt.Println(arrInt<nint, names, idx>(nnʗ12, 1, 2, (idx)3), arrInt<nint, names, off>(nnʗ12, 0, 0, (off)0));
    });
    var nnʗ13 = nn;
    @try("arr integer lo", [GoFunc("main.func48")] () => {
        arrInt<nint, names, idx>(nnʗ13, n, 2, i);
    });
    var nnʗ14 = nn;
    @try("arr of a type parameter", [GoFunc("main.func49")] () => {
        arrInt<nint, names, idx>(nnʗ14, 1, 2, i);
    });
    var nnʗ15 = nn;
    @try("arr of a signed type parameter", [GoFunc("main.func50")] () => {
        arrInt<nint, names, off>(nnʗ15, 1, 2, ((off)n) - 4);
    });
    var sʗ17 = s;
    @try("gen int", [GoFunc("main.func51")] () => {
        _ = gen(sʗ17, (nint)n - 1);
    });
    var sʗ18 = s;
    @try("gen idx", [GoFunc("main.func52")] () => {
        _ = gen(sʗ18, i);
    });
    ref var three = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡthree);
    @try("ptr", [GoFunc("main.func53")] () => {
        _ = ptr(Ꮡthree, u);
    });
    @unsafe.Pointer up = @unsafe.Pointer.FromPinnedBox(Ꮡthree);
    @try("view 2", [GoFunc("main.func54")] () => {
        _ = @unsafe.Pointer.View<nint>(up, 0, h, 3);
    });
    @try("view 3", [GoFunc("main.func55")] () => {
        _ = @unsafe.Pointer.View<nint>(up, 0, 1, h, 3);
    });
    @try("view lo", [GoFunc("main.func56")] () => {
        _ = @unsafe.Pointer.View<nint>(up, h, 3);
    });
    @try("view ok", [GoFunc("main.func57")] () => {
        var x = @unsafe.Pointer.View<nint>(up, p - ((uintptr)1 << 63) - 6, 3);
        x[0]++;
        fmt.Println(Ꮡthree.Value);
    });
    @try("element", [GoFunc("main.func58")] () => {
        _ = @unsafe.Pointer.ElementRef<nint>(up, h, 3);
    });
    @try("element address", [GoFunc("main.func59")] () => {
        _ = @unsafe.Pointer.Element<nint>(up, p, 3);
    });
    @try("element ok", [GoFunc("main.func60")] () => {
        fmt.Println(@unsafe.Pointer.ElementRef<nint>(up, u - ((nuint)1 << 63) - 4, 3));
    });
    var sʗ19 = s;
    @try("copy to view", [GoFunc("main.func61")] () => {
        @unsafe.Pointer.CopyInto<nint>(up, h, 3, sʗ19);
    });
    var sʗ20 = s;
    @try("copy from view", [GoFunc("main.func62")] () => {
        @unsafe.Pointer.CopyFrom<nint>(sʗ20, up, p, 3);
    });
    ref var r = ref heap(new rec(), out var Ꮡr);
    var rʗ1 = r;
    @try("inline", [GoFunc("main.func63")] () => {
        copy(rʗ1.b.slice(h), "xy"u8);
    });
    var rʗ2 = r;
    @try("inline 2", [GoFunc("main.func64")] () => {
        copy(rʗ2.b.slice(1, u), slice<byte>("xy"u8));
    });
    var rʗ3 = r;
    @try("inline ok", [GoFunc("main.func65")] () => {
        fmt.Println(copy(rʗ3.b.slice((nint)((uint64)1), u - ((nuint)1 << 63) - 2), slice<byte>("xyz"u8)), rʗ3.b.Clone());
    });
    @try("bytes of literal", [GoFunc("main.func66")] () => {
        _ = slice<byte>("abc"u8).slice(0, h);
    });
    var sʗ21 = s;
    @try("mixed", [GoFunc("main.func67")] () => {
        uint8 b = 1;
        uint32 w = 2;
        fmt.Println(sʗ21.slice(b, (nint)(w), u - ((nuint)1 << 63) - 2), sʗ21.slice(b, (uint64)(i - (idx)((uint64)1 << 63) - 3)), sʗ21.slice((nint)(n + 3), u - ((nuint)1 << 63) - 4));
    });
    var sʗ22 = s;
    @try("minus", [GoFunc("main.func68")] () => {
        _ = sʗ22.slice(0, (uint64)len(sʗ22) - 4);
    });
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func69")] () => {
        fmt.Println(recover()._<error>().Error());
    }, ref ᒐ);
    _ = str.slice(1, k());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static uint64 k() { return 18446744073709551615UL; }

} // end main_package
