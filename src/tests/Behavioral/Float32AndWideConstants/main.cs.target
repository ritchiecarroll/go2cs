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
{ return builtin.ConvertToType<T>(tie, 1.0000001F); }

internal static T onlyF32<T>()
    where T : /* ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(tie, 1.0000001F); }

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

internal static void main() {
    fmt.Println("== float32 rounds a constant once");
    float32 f = /* tie */ 1.0000001F;
    var g = (float32)/* tie */ 1.0000001F;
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
}

} // end main_package
