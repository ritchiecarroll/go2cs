namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using time = time_package;
using wide = ConstantsPastFloat64.wide_package;
using ConstantsPastFloat64;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

// const n = 1e1300; past float64: an expression that uses it is written as its value
// const d = 1e1299; past float64: an expression that uses it is written as its value
// const big = 1e400; past float64: an expression that uses it is written as its value
// const third = big / 3; past float64: an expression that uses it is written as its value
// const Mixed = 1e400 / 7; past float64: an expression that uses it is written as its value
internal static readonly GoBigConst whole = /* 1 << 500 */
    GoBigConst.Parse("3273390607896141870013189696827599152216642046043064789483291368096133796404674554883270092325904157150886684127560071009217256545885393053328527589376");
internal static UntypedFloat small => 1e-1300;
// const neg = -1e1300 / 3; past float64: an expression that uses it is written as its value
// const veryBig = 1e5000; past float64: an expression that uses it is written as its value
internal static readonly GoBigConst half = /* 1 << 80 */
    GoBigConst.Parse("1208925819614629174706176");
internal static UntypedFloat halfway => /* half + 0.5 */ 1.2089258196146292e+24;
// const cplx = 1e400 + 2i; past float64: an expression that uses it is written as its value

internal const bool isNeg = /* neg < 0 */ true;

// const a = 1e500 * (iota + 1) / 7; past float64: an expression that uses it is written as its value
// const b = 2.85714e+499; past float64: an expression that uses it is written as its value
// const c = 4.28571e+499; past float64: an expression that uses it is written as its value

partial struct T {
    internal float64 f;
}

partial struct celsius /*num:float64*/;

internal static void show(params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    fmt.Println(v.ꓸꓸꓸ);
}

internal static F generic<F>(F f)
    where F : /* ~float32 | ~float64 */ IAdditionOperators<F, F, F>, ISubtractionOperators<F, F, F>, IMultiplyOperators<F, F, F>, IDivisionOperators<F, F, F>, IIncrementOperators<F>, IDecrementOperators<F>, IUnaryNegationOperators<F, F>, IEqualityOperators<F, F, bool>, IComparisonOperators<F, F, bool>, new()
{ return f * builtin.ConvertToType<F>(/* (n / d) */ 10); }

internal static (float64, K) ratio<K>(float64 k, K v)
    where K : /* int | string */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{ return (k, v); }

internal static float64 first(float64 f, nint _) { return f; }

internal static @string pick(float64 x) {
    switch (ᐧ) {
    case {} when /* n < d */ false: {
        return "smaller";
    }
    case {} when x > /* third / big */ 0.3333333333333333D: {
        return "past a third";
    }}

    return "at most a third";
}

internal static void main() {
    // const local = 1e500 / 9; past float64: an expression that uses it is written as its value
    // const localWhole = 1e600; past float64: an expression that uses it is written as its value
    float64 x = /* n / d */ 10D;
    show(x, (float64)(/* n / 1e1298 */ 100D), (float64)(/* third / 1e399 */ 3.3333333333333335D), (float64)(/* big / third */ 3D));
    float32 f32 = /* third / 1e400 */ 0.33333334F;
    show(f32, (float64)(/* Mixed / big */ 0.14285714285714285D), (float64)(/* local / 1e499 */ 1.1111111111111112D), (nint)(/* whole / (whole - 1) */ 1L), (float64)(/* small * n */ 1D), (float64)(/* localWhole / 1e599 */ 10D));
    show((float64)(/* neg / n */ -0.3333333333333333D), /* neg < 0 */ true, /* third > big */ false, /* n > d */ true, /* n == 1e1300 */ true, (float64)(/* veryBig / 1e4999 */ 10D), /* veryBig > n */ true);
    show((nint)((nint)(10L)), new T(/* n / d */ 10D), (float64)(/* -third / 1e399 */ -3.3333333333333335D), (float64)(/* +local / 1e500 */ 0.1111111111111111D), isNeg, !(/* third > big */ false), /* n > d */ true && /* neg < 0 */ true);
    complex128 z = complex(/* third / 1e400 */ 0.3333333333333333D, (float64)1D);
    show(z, /* n / d */ 10F, (uint8)((uint8)(100UL)), (celsius)(/* b / a */ 2D), (float64)(/* c / a */ 3D), /* half < halfway */ true, (float64)(/* halfway - half */ 0.5D));
    show((float64)(/* real(cplx) / 1e399 */ 10D), /* imag(cplx) */ 2D, (complex128)(/* cplx / big */ 1D), /* cplx == big */ false, /* complex(neg, 0) == neg */ true);
    show((float64)(/* min(n, 5) */ 5D), (float64)(/* max(neg, 2.5) */ 2.5D), (float64)(/* min(1.5, veryBig, third) */ 1.5D), (float64)(/* max(d, n) / n */ 1D));
    show(generic((float32)1.5F), generic(2.5D), pick(0.5D), pick(0.1D));
    if (/* neg > 0 */ false) {
        show("positive");
    } else if (/* local != third */ true) {
        show("negative");
    }
    for (nint i = 0; i < (nint)(10L); i += 4) {
        show(i, (float64)i / /* (n / d) */ 10D);
    }
    const float64 e = /* n / d */ 10;
    // const firstBig = 1e310 * 1i; past float64: an expression that uses it is written as its value
    const nint second = 7;
    const float64 decade = /* 1e2000 / 1e1999 */ 10;
    show(e, (nint)(second), (float64)(decade), (float64)(/* imag(firstBig) / 1e309 */ 10D), (time.Duration)(10L), (@string)(rune)((rune)(75L)), /* math.MaxFloat64*2 > n */ false);
    switch (/* n / d */ 10D) {
    case var ᴛ when ᴛ == 9D: {
        // const unused = 1e1300 / 3; past float64: an expression that uses it is written as its value
        show("nine");
        break;
    }
    case var ᴛ when ᴛ == /* 1e1301 / 1e1300 */ 10D || ᴛ == /* big / 1e398 */ 100D: {
        show("ten");
        break;
    }}

    var list = new slice<nint>((nint)(10L), (nint)(20L));
    list[(nint)(9L)] = (nint)(3072L);
    list[0] += (nint)(100L);
    nuint y = (nuint)7;
    y %= (nuint)(5UL);
    show(list[9], list[..(int)((nint)(2L))], len(list), cap(list), y, (float64)(/* -(n / d) */ -10D), (nint)(~(nint)((nint)(10L))), /* 1e1300 / 1e1299 */ 10D, /* 1e1300 > 1e400/3 */ true);
    int8 i8 = (int8)(-1L);
    any arg = (float64)(/* n / d */ 10D);
    complex64 c64 = (complex64)complex(/* big / 1e400 */ 1F, /* cplx / cplx */ 1F);
    var (ᴛ1, ᴛ2) = ratio<nint>(/* n / d */ 10D, 1);
    show(i8, arg, c64, first(ᴛ1, ᴛ2), (float64)(/* wide.Big / 1e1300 */ 10D), /* wide.Big > n */ true, (float64)(/* wide.Third / wide.Big */ 0.3333333333333333D));
    var arr = new nint[]{}.array(10);
    show(len(arr), (nint)(1024L), slice<float64>([/* n / d */ 10D, /* third / big */ 0.3333333333333333D]), new map<bool, nint>{[/* n > d */ true] = 1});
    x *= /* third / big */ 0.3333333333333333D;
    show(x, x < /* third / 1e399 */ 3.3333333333333335D, x + /* n / d */ 10D, x == /* big / 1e400 */ 1D);
}

} // end main_package
