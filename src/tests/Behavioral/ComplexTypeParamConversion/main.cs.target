namespace go;

using fmt = fmt_package;
using cmplx = math.cmplx_package;
using math;

partial class main_package {

partial interface Cplx<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex64 | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}
partial struct C64 /*num:complex64*/;
partial struct C128 /*num:complex128*/;
partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~int | ~float32 | ~float64 | Cplx
    // Derived operators: +, -, *, /, ==, !=
}

internal static complex128 wide<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToComplex128(v); }
internal static complex64 narrow<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return (complex64)builtin.ConvertToComplex128(v); }
internal static (C64, C128) named<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return ((C64)(complex64)builtin.ConvertToComplex128(v), (C128)builtin.ConvertToComplex128(v)); }
internal static float64 re<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return real(builtin.ConvertToComplex128(v)); }
internal static float64 im<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return imag(builtin.ConvertToComplex128(v)); }
internal static float64 abs<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return cmplx.Abs(builtin.ConvertToComplex128(v)); }
internal static T back<T>(complex128 v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>((complex128)v); }
internal static T back64<T>(complex64 v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>((complex128)v); }
internal static T fromNamed<T>(C128 v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>((complex128)v); }
internal static B across<A, B>(A v)
    where A : /* Cplx */ IAdditionOperators<A, A, A>, ISubtractionOperators<A, A, A>, IMultiplyOperators<A, A, A>, IDivisionOperators<A, A, A>, IIncrementOperators<A>, IDecrementOperators<A>, IUnaryNegationOperators<A, A>, IEqualityOperators<A, A, bool>, new()
    where B : /* Cplx */ IAdditionOperators<B, B, B>, ISubtractionOperators<B, B, B>, IMultiplyOperators<B, B, B>, IDivisionOperators<B, B, B>, IIncrementOperators<B>, IDecrementOperators<B>, IUnaryNegationOperators<B, B>, IEqualityOperators<B, B, bool>, new()
{ return builtin.ConvertToType<B>(builtin.ConvertToComplex128(v)); }
internal static T same<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return (T)v; }
internal static T scale<T>(T v, float64 f)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>((complex128)builtin.ConvertToComplex128(v) * complex(f, 0D)); }
internal static (complex64, complex128) only64<T>(T v)
    where T : /* ~complex64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    return ((complex64)builtin.ConvertToComplex128(v), builtin.ConvertToComplex128(v));
}
internal static complex128 only128<T>(T v)
    where T : /* ~complex128 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToComplex128(v); }
internal static complex128 sum<T>(params variadic<T> vsʗp)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    var vs = vsʗp.sslice();

    complex128 s = default;
    foreach (var (_, v) in range(vs)) {
        s += builtin.ConvertToComplex128(v);
    }
    return s;
}
internal static any boxed<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToComplex128(v); }

internal static complex128 parts<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    var c = builtin.ConvertToComplex128(v);
    return complex(imag(c), real(c));
}

internal static bool realOf<T>(T v)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToComplex128(v) == builtin.ConvertToComplex128(v * builtin.ConvertToType<T>(1)); }

internal static void main() {
    var (a, b) = ((complex64)(1.1F + 2.2F.i()), 3.3D + -4.4D.i());
    fmt.Println(wide(a), wide(b), wide((C64)a), wide((C128)b));
    fmt.Println(narrow(a), narrow(b), narrow((C64)a), narrow((C128)b));
    var (ᴛ1, ᴛ2) = named(a);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = named((C128)b);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(re(a), im(b), abs((C64)(3F + 4F.i())));
    fmt.Println(back<complex64>(b), back<C64>(b), back<complex128>(b), back<C128>(b));
    fmt.Println(back64<complex64>(a), back64<C128>(a), fromNamed<complex64>((C128)b), fromNamed<C64>((C128)b));
    fmt.Println(across<complex64, C128>(a), across<C128, complex64>((C128)b), same((C64)a));
    fmt.Println(scale((C64)a, 2D), scale(b, 0.5D));
    var (ᴛ5, ᴛ6) = only64((C64)a);
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(only128((C128)b), sum(a, a), sum((C128)b, (C128)1D, (C128)(2D.i())), parts((C64)a), realOf(b));
    fmt.Printf("%T %T %T\n"u8, boxed(a), back<C64>(b), across<complex64, C128>(a));
}

} // end main_package
