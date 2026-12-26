namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Cplx<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex64 | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}
partial interface Number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}
partial struct C128 /*num:complex128*/;
partial struct Text /*@string*/;

partial interface Narrowed<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex128 | ~string
    // Derived operators: +, ==, !=
    //  Type constraints: Cplx
    // Derived operators: +, -, *, /, ==, !=
}
partial interface Reversed<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: Cplx
    // Derived operators: +, -, *, /, ==, !=
    //  Type constraints: ~string | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}
partial interface Exact<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex128 | ~string
    // Derived operators: +, ==, !=
    //  Type constraints: complex128 | C128 | string
    // Derived operators: +, ==, !=
    //  Type constraints: Cplx
    // Derived operators: +, -, *, /, ==, !=
}
partial interface IntLike<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int64 | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    //  Type constraints: ~int | ~int64 | ~[]byte
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}
partial interface Words<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string | ~int
    // Derived operators: +, ==, !=, <, <=, >, >=
    //  Type constraints: ~string | ~[]byte
    // Derived operators: +, ==, !=, <, <=, >, >=
}
partial interface Slices<ΔT> {
    //  Type constraints: ~[]int | ~string
    // Derived operators: none
    //  Type constraints: ~[]int | ~map[int]int
    // Derived operators: none
}
partial interface Shown<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    fmt.Stringer
{
    //  Type constraints: ~int | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}
partial struct Age /*num:nint*/;

public static @string String(this Age a) { return fmt.Sprintf("age %d"u8, (nint)a); }

internal static UntypedInt k => 2;

internal static bool eq<T>(T v)
    where T : /* Narrowed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(1)) || AreEqual(builtin.ConvertToType<T>(2D.i()), v) || !AreEqual(v, v); }
internal static bool ne<T>(T v)
    where T : /* Reversed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return !AreEqual(v, builtin.ConvertToType<T>(1)); }
internal static @string sw<T>(T v)
    where T : /* Exact */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(1)): {
        return "one";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(2D.i())): {
        return "two i";
    }}

    return "other";
}
internal static (T, bool) decl<T>(T v)
    where T : /* Narrowed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    T o = builtin.ConvertToType<T>(1);
    T p = builtin.ConvertToType<T>(k), q = builtin.ConvertToType<T>(3D.i());
    return (o + p * q, AreEqual(v, o));
}
internal static T arith<T>(T v)
    where T : /* Narrowed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(2) + builtin.ConvertToType<T>(1) - quo(v, builtin.ConvertToType<T>(k)); }
internal static T conv<T>()
    where T : /* Narrowed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(1) + builtin.ConvertToType<T>(2D.i()); }
internal static T ret<T>()
    where T : /* Narrowed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(5); }

internal static T set<T>(T v)
    where T : /* Narrowed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    v = builtin.ConvertToType<T>(3);
    v += builtin.ConvertToType<T>(1);
    return -v;
}

internal static T ints<T>(T v)
    where T : /* IntLike */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    v++;
    return v * builtin.ConvertToType<T>(2) + (builtin.ConvertToType<T>(k) << 3) % builtin.ConvertToType<T>(7);
}

internal static bool intEq<T>(T v)
    where T : /* IntLike */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(4)); }
internal static (nint, @string, bool) words<T>(T v)
    where T : /* Words */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (len(v), v.ToGoString() + "!", AreEqual(v, builtin.StringToType<T>("ab"))); }
internal static T wordAdd<T>(T v)
    where T : /* Words */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v + builtin.StringToType<T>("c"); }

internal static (nint, T) sl<T>(T v)
    where T : /* Slices */ ISlice<nint>, ISupportMake<T>, ISliceWrap<T, nint>, new()
{
    v = append(v, (nint)4);
    return (v[0], builtin.subslice<T, nint>(v, 1));
}

internal static partial @string shown<T>(T v)
    where T : Shown<T>, new()
{ return fmt.Sprint(v + builtin.ConvertToType<T>(1), v.String()); }

internal static void main() {
    fmt.Println(eq(complex(1D, 0D)), eq((C128)2D.i()), eq(3D.i()));
    fmt.Println(ne((C128)1D), ne(complex(2D, 0D)));
    fmt.Println(sw((C128)1D), sw((complex128)2D.i()), sw((C128)7D));
    var (ᴛ1, ᴛ2) = decl((C128)1D);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = decl((complex128)2D);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(arith((C128)2D.i()), conv<C128>(), ret<complex128>(), set((C128)0D));
    fmt.Println(ints<nint>(3), ints((int64)4), intEq<nint>(4), intEq((int64)5));
    var (ᴛ5, ᴛ6, ᴛ7) = words((Text)(@string)"ab");
    fmt.Println(ᴛ5, ᴛ6, ᴛ7);
    fmt.Println(wordAdd((@string)"ab"), wordAdd((Text)(@string)"z"));
    var (ᴛ8, ᴛ9) = sl(slice<nint>([1, 2]));
    fmt.Println(ᴛ8, ᴛ9);
    fmt.Println(shown((Age)3));
    fmt.Printf("%T %T\n"u8, ret<C128>(), wordAdd((Text)(@string)"z"));
}

} // end main_package
