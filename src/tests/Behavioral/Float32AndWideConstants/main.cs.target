namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedFloat tie => /* 1 + 1.0/(1<<24) + 1.0/(1<<60) */ 1.0000000596046448;

partial struct F32 /*num:float32*/;

internal static T id<T>(T x)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x; }

internal static T half<T>(T x)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x / builtin.ConvertToType<T>(2); }

internal static T tieAs<T>()
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(/* tie */ 1.0000000596046448D, 1.0000001F); }

internal static T onlyF32<T>()
    where T : /* ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(/* tie */ 1.0000000596046448D, 1.0000001F); }

internal static readonly GoBigConst big = /* 1 << 70 */
    GoBigConst.Parse("1180591620717411303424");

internal static T bigAs<T>()
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(/* big */ 1180591620717411303424D); }

internal static T litAs<T>()
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(1180591620717411303424D); }

internal static T scale<T>(T x)
    where T : /* ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x * builtin.ConvertToType<T>(2); }

internal static T mixed<T>()
    where T : /* ~int64 | ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(1152921573326323713L, 1.1529216e+18F); }

internal static T mixedU<T>()
    where T : /* ~uint64 | ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(9223372586610589697UL, 9.223373e+18F); }

internal static readonly GoBigConst wide = /* 1<<70 + 1<<46 + 1 */
    GoBigConst.Parse("1180591691086155481089");

internal static UntypedFloat quarter => 0.25;

internal static T quarterAs<T>()
    where T : /* ~float64 | ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(/* quarter */ 0.25D); }

internal static T quarterConv<T>()
    where T : /* ~float64 | ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(/* quarter */ 0.25D); }

internal static T plusQuarter<T>(T x)
    where T : /* ~float64 | ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x + builtin.ConvertToType<T>(/* quarter */ 0.25D); }

internal static UntypedInt ubig => /* 1<<63 + 1<<39 + 1 */ 9223372586610589697;

internal static T ubigAs<T>()
    where T : /* ~uint64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(/* ubig */ 9223372586610589697UL); }

internal static T plusUbig<T>(T x)
    where T : /* ~uint64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x + builtin.ConvertToType<T>(/* ubig */ 9223372586610589697UL); }

internal static void main() {
    fmt.Println("== float32 rounds a constant once");
    float32 f = /* tie */ 1.0000001F;
    float32 g = /* float32(tie) */ 1.0000001F;
    F32 nf = ((F32)(/* tie */ 1.0000001F));
    fmt.Println(f, g, nf, f == g, id<float32>(/* tie */ 1.0000001F), half<float32>(/* tie */ 1.0000001F));
    fmt.Println(tieAs<float32>(), tieAs<F32>(), onlyF32<float32>(), tieAs<float64>());
    fmt.Printf("%T %T\n"u8, nf, tieAs<F32>());
    const float32 easy = 0.1f;
    float32 e = easy;
    fmt.Println(e, tieAs<float64>(), id<float64>(tie));

    fmt.Println("== constants past 64 bits as a type parameter");
    fmt.Println(bigAs<float64>(), bigAs<float32>(), litAs<float64>(), litAs<F32>());
    fmt.Println(scale<float64>((float64)big), scale((float64)(4611686018427387904D)));

    fmt.Println("== integer constants with a float32 term, and float32 slots past a bare reference");
    fmt.Println(mixed<int64>(), mixed<float32>(), mixedU<uint64>(), mixedU<float32>());
    float32 e2 = /* -tie */ -1.0000001F;
    float32 i2 = /* wide */ 1.1805918e+21F;
    fmt.Println(e2, i2);

    fmt.Println("== a named untyped float constant as a type parameter");
    fmt.Println(quarterAs<float64>(), quarterAs<float32>(), quarterConv<float64>(), plusQuarter<float64>(1D));

    fmt.Println("== a named untyped integer constant past int64 as a type parameter");
    fmt.Println(ubigAs<uint64>(), ubigAs<float64>(), plusUbig<uint64>(1), plusUbig<float64>(1D));
}

} // end main_package
