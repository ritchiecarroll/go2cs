namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial E element<S, E, I>(S s, I i)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where I : /* uint | uint64 | int64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return s[global::go.golib.SliceBound.Index(i)].ΔCopy(); }

internal static partial E elementOf<E, I>(slice<E> s, I i)
    where I : /* ~uint | ~uint64 | ~uintptr | ~uint8 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return s[global::go.golib.SliceBound.Index(i)].ΔCopy(); }

internal static partial E elementAt<E, I>(slice<E> s, I i)
    where I : /* ~int8 | ~int64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return s[(nint)(builtin.ConvertToUInt64<I>(i))].ΔCopy(); }

internal static partial nint ofArray<I>(/*[3]*/ array<nint> a, I i)
    where I : /* ~int | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{
    a = a.Clone();

    return a[global::go.golib.SliceBound.Index(i)];
}

internal static partial (nint, ж<nint>) behindPointer<I>(/*[3]*/ ж<array<nint>> Ꮡa, I i)
    where I : /* ~int | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{
    ref var a = ref Ꮡa.DerefOrNull();

    return (a[global::go.golib.SliceBound.Index(i)], Ꮡa.at<nint>(global::go.golib.SliceBound.Index(i)));
}

internal static partial byte ofText<T, I>(T s, I i)
    where T : /* ~string | ~[]byte */ IByteSeq<T, byte>, new()
    where I : /* ~int | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return s[global::go.golib.SliceBound.Index(i)]; }

internal static partial byte ofLiteral<I>(I i)
    where I : /* ~int | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return builtin.LiteralByteAt("abc"u8, global::go.golib.SliceBound.Index(i)); }

internal static partial ж<nint> change<I>(slice<nint> s, I i, nint v)
    where I : /* ~int | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{
    s[global::go.golib.SliceBound.Index(i)] = v;
    s[global::go.golib.SliceBound.Index(i)]++;

    return Ꮡ(s, global::go.golib.SliceBound.Index(i));
}

internal static nint calls;

internal static slice<nint> called() {
    calls++;

    return [4, 5, 6];
}

internal static partial nint ofCall<I>(I i)
    where I : /* ~int | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return called()[global::go.golib.SliceBound.Index(i + builtin.ConvertToType<I>(1))]; }

internal static partial void eachIndex<I>(@string what, I i)
    where I : /* ~int | ~uint64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{
    var s = slice<nint>([1, 2, 3]);
    caught(what + " array"u8, [GoFunc("eachIndex[...].func1")] () => {
        fmt.Println(ofArray(array<nint>([1, 2, 3]), i));
    });
    caught(what + " pointer"u8, [GoFunc("eachIndex[...].func2")] () => {
        var (x, p) = behindPointer(Ꮡ(array<nint>([1, 2, 3])), i);
        fmt.Println(x, p.Value);
    });
    caught(what + " string"u8, [GoFunc("eachIndex[...].func3")] () => {
        fmt.Println(ofText((@string)"abc", i));
    });
    caught(what + " bytes"u8, [GoFunc("eachIndex[...].func4")] () => {
        fmt.Println(ofText(slice<byte>("abc"u8), i));
    });
    caught(what + " literal"u8, [GoFunc("eachIndex[...].func5")] () => {
        fmt.Println(ofLiteral(i));
    });
    var sʗ1 = s;
    caught(what + " change"u8, [GoFunc("eachIndex[...].func6")] () => {
        fmt.Println(change(sʗ1, i, 9).Value, sʗ1[1]);
    });
    caught(what + " call"u8, [GoFunc("eachIndex[...].func7")] () => {
        fmt.Println(ofCall(i));
    });
    caught(what + " calls"u8, [GoFunc("eachIndex[...].func8")] () => {
        throw panic(calls);
    });
}

internal static void indexes() {
    var s = slice<@string>(["a", "b", "c"]);
    var sʗ1 = s;
    caught("element uint64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func1")] () => {
        element<slice<@string>, @string, uint64>(sʗ1, ~(uint64)0 - 10);
    });
    var sʗ2 = s;
    caught("element uint", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func2")] () => {
        element<slice<@string>, @string, nuint>(sʗ2, ~(nuint)0 - 10);
    });
    var sʗ3 = s;
    caught("element int64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func3")] () => {
        element<slice<@string>, @string, int64>(sʗ3, (int64)(-11));
    });
    var sʗ4 = s;
    caught("element past the end", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func4")] () => {
        element<slice<@string>, @string, uint64>(sʗ4, (uint64)3);
    });
    var sʗ5 = s;
    caught("element", [GoFunc("indexes.func5")] () => {
        throw panic(element<slice<@string>, @string, uint64>(sʗ5, (uint64)2));
    });
    var sʗ6 = s;
    caught("elementOf uint64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func6")] () => {
        elementOf(sʗ6, ~(uint64)0);
    });
    var sʗ7 = s;
    caught("elementOf u64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func7")] () => {
        elementOf(sʗ7, ~((u64)((u64)0)) - 10);
    });
    var sʗ8 = s;
    caught("elementOf uintptr", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func8")] () => {
        elementOf(sʗ8, ~(uintptr)0);
    });
    var sʗ9 = s;
    caught("elementOf uint8", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func9")] () => {
        elementOf(sʗ9, (uint8)255);
    });
    var sʗ10 = s;
    caught("elementOf", [GoFunc("indexes.func10")] () => {
        throw panic(elementOf(sʗ10, (uint8)1));
    });
    var sʗ11 = s;
    caught("elementAt int8", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func11")] () => {
        elementAt(sʗ11, (int8)(-3));
    });
    var sʗ12 = s;
    caught("elementAt int64", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("indexes.func12")] () => {
        elementAt(sʗ12, 1099511627776L);
    });
    eachIndex("uint64", (uint64)1);
    eachIndex("large uint64", ~(uint64)0 - 10);
    eachIndex("large u64", ~((u64)((u64)0)) - 10);
    eachIndex("uint64 low bits", (uint64)1 << 40);
    eachIndex<nint>("negative", -11);
}

} // end main_package
