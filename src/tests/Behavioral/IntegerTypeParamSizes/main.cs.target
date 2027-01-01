namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Integer<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int8 | ~int32 | ~int64 | ~uint | ~uint8
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial struct size /*num:uint8*/;
partial struct names /*[]@string*/;

internal static slice<T> iota1<T>(T n)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var s = new slice<T>((nint)(builtin.ConvertToUInt64<T>(n)));
    foreach (var i in range(len(s))) {
        s[i] = builtin.ConvertToType<T>(i);
    }
    return s;
}

internal static (nint, nint) buf<T>(T n)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var b = new slice<byte>((nint)(builtin.ConvertToUInt64<T>(n)), (nint)(builtin.ConvertToUInt64<T>(n + builtin.ConvertToType<T>(2))));
    return (len(b), cap(b));
}

internal static slice<array<nint>> rows<T>(T n)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return GoReflect.WithElemDims(new slice<array<nint>>((nint)(builtin.ConvertToUInt64<T>(n)), () => new(2)), 2); }
internal static (names, slice<names>) named<T>(T n)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (new names((nint)(builtin.ConvertToUInt64<T>(n))), new slice<names>((nint)(builtin.ConvertToUInt64<T>(n)), (nint)(builtin.ConvertToUInt64<T>(builtin.ConvertToType<T>(2) * n)))); }
internal static nint ch<T>(T n)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return cap(new channel<nint>((nint)(builtin.ConvertToUInt64<T>(n)))); }
internal static nint hint<T>(T n)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return len(new map<nint, nint>((nint)(builtin.ConvertToUInt64<T>(n)))); }
internal static S mk<S, E, N>(N n, N c)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where N : /* Integer */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return make<S>((nint)(builtin.ConvertToUInt64<N>(n)), (nint)(builtin.ConvertToUInt64<N>(c))); }
internal static S mk64<S, E>(int64 n)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return make<S>((nint)(n)); }
internal static M mkMap<M, K, V>(nuint n)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return make<M>((nint)(n)); }

internal static nint at<T>(slice<nint> s, T i)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return s[(nint)(builtin.ConvertToUInt64<T>(i))]; }
internal static byte @char<T>(@string s, T i)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return s[(nint)(builtin.ConvertToUInt64<T>(i))]; }
internal static byte letter<T>(T i)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.LiteralByteAt("hello"u8, (nint)(builtin.ConvertToUInt64<T>(i))); }
internal static (ж<nint>, ж<nint>) addr<T>(slice<nint> s, /*[4]*/ ж<array<nint>> a, T i)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (Ꮡ(s, (nint)(builtin.ConvertToUInt64<T>(i))), a.at<nint>((nint)(builtin.ConvertToUInt64<T>(i)))); }

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    fmt.Println(iota1((nint)3), iota1((uint8)4), iota1((int64)2), len(iota1((size)6)));
    var (ᴛ1, ᴛ2) = buf<nint>(3);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println((rows((nuint)2)).OrTypedNil(2L), ch((nuint)5), hint((int32)7));
    var (a, b) = named((int8)2);
    fmt.Println(len(a), len(b), cap(b));
    var s = mk<slice<@string>, @string, nint>(2, 5);
    fmt.Println(len(s), cap(s), len(mk<slice<nint>, nint, size>((size)3, 4)), len(mk64<names, @string>(3)), len(mkMap<map<nint, nint>, nint, nint>(4)));

    var (p, q) = addr(slice<nint>([1, 2, 3]), Ꮡ(array<nint>([5, 6, 7, 8])), (uint8)2);
    p.Value++;
    var evalᴛ1 = at(slice<nint>([5, 6]), (size)1);
    var evalᴛ2 = @char("abc", (int64)2);
    var evalᴛ3 = letter((int8)1);
    fmt.Println(p.Value, q.Value, evalᴛ1, evalᴛ2, evalᴛ3);

    @try("length", [GoFunc("main.func1")] () => {
        var (ᴛ3, ᴛ4) = buf<nint>(-1);
        fmt.Println(ᴛ3, ᴛ4);
    });
    @try("int8 length", [GoFunc("main.func2")] () => {
        fmt.Println(iota1((int8)(-3)));
    });
    @try("capacity", [GoFunc("main.func3")] () => {
        mk<slice<nint>, nint, nint>(5, 2);
    });
    @try("channel", [GoFunc("main.func4")] () => {
        fmt.Println(ch<nint>(-1));
    });
    @try("slice index", [GoFunc("main.func5")] () => {
        fmt.Println(at<nint>(slice<nint>([1]), 5));
    });
    @try("string index", [GoFunc("main.func6")] () => {
        fmt.Println(@char("abc", (uint8)200));
    });
    @try("array index", [GoFunc("main.func7")] () => {
        addr<nint>(new slice<nint>(9), Ꮡ(new nint[]{}.array(4)), 7);
    });
}

} // end main_package
