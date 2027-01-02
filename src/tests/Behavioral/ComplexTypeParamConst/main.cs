namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Integer<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface Float<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~float32 | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial interface Complex<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex64 | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}

partial struct Wave /*num:complex64*/;

partial struct Phase /*num:complex128*/;

partial struct Celsius /*num:float64*/;

partial struct Count /*num:int32*/;

internal static T sum<T>(slice<T> s)
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Integer | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    T sum = builtin.ConvertToType<T>(0);
    foreach (var (_, v) in range(s)) {
        sum += v;
    }
    return sum;
}

internal static T product<T>(slice<T> s)
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Integer | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    if (s == nil) {
        return builtin.ConvertToType<T>(1);
    }
    T product = builtin.ConvertToType<T>(1);
    foreach (var (_, v) in range(s)) {
        product *= v;
    }
    return product;
}

internal static T next<T>(T v)
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Integer | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return v + builtin.ConvertToType<T>(1); }

internal static T twice<T>(T v)
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Integer | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(2) * v - builtin.ConvertToType<T>(1); }

internal static T up<T>(T v)
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Integer | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    v++;
    v += builtin.ConvertToType<T>(3);
    v--;
    return v;
}

internal static bool isZero<T>(T v)
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Integer | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(0)); }

internal static bool notOne<T>(T v)
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return !AreEqual(builtin.ConvertToType<T>(1), v); }

internal static bool isUnit<T>(T v)
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(1D.i())); }

internal static @string name<T>(T v)
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(0)): {
        return "zero";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(1)) || AreEqual(ᴛ, builtin.ConvertToType<T>(-1)): {
        return "real unit";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(2D.i())): {
        return "two i";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(1D + 2D.i())): {
        return "one two i";
    }}

    return "other";
}

internal static @string sign<T>(T v)
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    switch (ᐧ) {
    case {} when AreEqual(v, builtin.ConvertToType<T>(1)): {
        return "one";
    }
    case {} when AreEqual(v, builtin.ConvertToType<T>((-1D).i())): {
        return "minus i";
    }}

    return "other";
}

internal static T add<T>(T a, T b)
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return a + b; }

internal partial struct places_p<T> /*dyn*/ {
    internal T v;
}

internal static slice<T> places<T>()
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    T a = builtin.ConvertToType<T>(1), b = builtin.ConvertToType<T>(2D.i());
    var c = builtin.ConvertToType<T>(3);
    var d = builtin.ConvertToType<T>(0.5D + 1D.i());
    a = builtin.ConvertToType<T>(4);
    var m = new map<@string, T>{["k"] = builtin.ConvertToType<T>(5)};
    m["l"] = builtin.ConvertToType<T>(6D.i());
    var ch = new channel<T>(1);
    ch.ᐸꟷ(builtin.ConvertToType<T>(7));
    var p = new places_p<T>(v: builtin.ConvertToType<T>(8));
    p.v += builtin.ConvertToType<T>(0.25D);
    var arr = array<T>([builtin.ConvertToType<T>(9), builtin.ConvertToType<T>((-10D).i())]);
    var evalᴛ1 = add(a, builtin.ConvertToType<T>(1));
    var evalᴛ2 = add(builtin.ConvertToType<T>(2D + -1D.i()), b);
    var evalᴛ3 = ᐸꟷ(ch);
    return append(slice<T>([a, b, c, d, evalᴛ1, evalᴛ2, m["k"], m["l"], evalᴛ3, p.v, arr[0], arr[1]]), builtin.ConvertToType<T>(11), builtin.ConvertToType<T>(12D.i()));
}

internal static (T, T) pair<T>()
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return (builtin.ConvertToType<T>(1), builtin.ConvertToType<T>((-2D).i())); }

internal static UntypedInt one => 1;
internal static UntypedFloat half => 0.5;
internal static UntypedComplex unit => /* 1i */ 1D.i();
internal static UntypedComplex flat => /* 3 + 0i */ 3D + 0D.i();
internal static UntypedInt big => /* 1 << 40 */ 1099511627776;
internal static UntypedFloat third => /* 1.0 / 3 */ 0.3333333333333333;
internal static UntypedComplex corner => /* third + third*1i */ 0.3333333333333333D + 0.3333333333333333D.i();
internal static UntypedFloat tie => /* 1 + 1.0/(1<<24) + 1.0/(1<<60) */ 1.0000000596046448;
internal static complex64 typed => /* 2 - 3i */ 2F + -3F.i();
internal static UntypedComplex tieHalf => /* tie + 2i */ 1.0000000596046448D + 2D.i();

internal static slice<T> named<T>()
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    return slice<T>([builtin.ConvertToType<T>(one), builtin.ConvertToType<T>(/* half */ 0.5D), builtin.ConvertToType<T>(/* unit */ 1D.i()), builtin.ConvertToType<T>(/* flat */ 3), builtin.ConvertToType<T>(big), builtin.ConvertToType<T>(/* third */ 0.3333333333333333D), builtin.ConvertToType<T>(/* corner */ 0.3333333333333333D + 0.3333333333333333D.i()), typed2<T>(), builtin.ConvertToType<T>(/* tie */ 1.0000000596046448D, 1.0000001F), builtin.ConvertToType<T>(/* tieHalf */ 1.0000000596046448D + 2D.i(), 1.0000001F + 2F.i()), builtin.ConvertToType<T>(-1), builtin.ConvertToType<T>(5), builtin.ConvertToType<T>((rune)'a'), builtin.ConvertToType<T>(1099511627776L), builtin.ConvertToType<T>(11D + 2D.i()), builtin.ConvertToType<T>(/* -unit */ (-1D).i())]);
}

internal static T typed2<T>()
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(2D + -3D.i()); }

internal static T wide<T>(T v)
    where T : /* go2cs/ComplexTypeParamConst.Integer | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return v + builtin.ConvertToType<T>(2); }

internal static T small<T>()
    where T : /* ~int8 | ~complex64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(100); }

partial struct Acc<T>
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    internal T total;
}

public static ж<Acc<T>> Add<T>(this ж<Acc<T>> Ꮡa, T v)
    where T : /* go2cs/ComplexTypeParamConst.Float | go2cs/ComplexTypeParamConst.Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    ref var a = ref Ꮡa.DerefOrNull();

    if (AreEqual(v, builtin.ConvertToType<T>(0))) {
        a.total = builtin.ConvertToType<T>(0);
        return Ꮡa;
    }
    a.total = a.total * builtin.ConvertToType<T>(2) + quo(v, builtin.ConvertToType<T>(4));
    return Ꮡa;
}

internal static partial any boxed<T>()
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    [GoFunc("boxed[...].func1")] T f() => builtin.ConvertToType<T>(1);
    T v = builtin.ConvertToType<T>(1);
    return AreEqual(f(), v);
}

internal static bool holds<T>(any v)
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    var (t, ok) = v._<T>(ᐧ);
    return ok && AreEqual(t, builtin.ConvertToType<T>(1));
}

internal static any anyOf<T>()
    where T : /* Complex */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    T v = builtin.ConvertToType<T>(1);
    return v;
}

internal static void main() {
    fmt.Println(sum(slice<nint>([1, 2, 3])), sum(slice<uint8>([200, 100])), sum(slice<float32>([0.5F, 1.25F])), sum(slice<float64>([])), sum(slice<Count>([4, 5])), sum(slice<Celsius>([1.5D])));
    fmt.Println(sum(slice<complex64>([1F + 2F.i(), 3F])), sum(slice<complex128>([1D.i(), 1D.i()])), sum(slice<Wave>([2F, 1F.i()])), sum(slice<Phase>([0.5D, 0.25D.i()])), sum(slice<uintptr>([7])));
    fmt.Println(product(slice<int8>([2, 3])), product(slice<float64>([0.5D, 4D])), product(slice<complex64>([1F.i(), 1F.i()])), product(slice<complex128>([2D.i(), 3D])), product(slice<Wave>(default)), product(slice<Phase>([1D.i(), 2D])));
    fmt.Println(next<nint>(1), next((int16)(-1)), next((uint64)9), next(1.5D), next((complex64)2F.i()), next(complex(1D, 2D)), next((Wave)1F.i()), next((Phase)3D));
    fmt.Println(twice<nint>(4), twice((Celsius)2.5D), twice((complex64)(1F + 1F.i())), twice(complex(0D, 2D)), twice((Phase)1D.i()));
    fmt.Println(up<nint>(1), up(2.5D), up((uint8)255), up((complex64)1F.i()), up(complex(1D, 1D)), up((Wave)2F), up((Phase)(-3D)));

    fmt.Println(isZero<nint>(0), isZero((int64)3), isZero(0.0D), isZero((float32)1F), isZero((complex64)0F), isZero(complex(0D, 1D)), isZero((Wave)0F), isZero((Phase)1D));
    fmt.Println(notOne((complex64)1F), notOne(complex(1D, 0D)), notOne((Wave)1F), notOne((Phase)1D), notOne(complex(1D, 1D)));
    fmt.Println(isUnit((complex64)1F.i()), isUnit(complex(0D, 1D)), isUnit((Wave)1F.i()), isUnit((Phase)1D.i()), isUnit((Phase)1D));
    fmt.Println(name((complex64)0F), name(complex(-1D, 0D)), name((Wave)2F.i()), name((Phase)(1D + 2D.i())), name(complex(3D, 0D)));
    fmt.Println(sign((complex64)1F), sign(complex(0D, -1D)), sign((Wave)/* -1i */ (Wave)((-1F).i())), sign((Phase)2D));

    fmt.Println(places<complex64>());
    fmt.Println(places<complex128>());
    fmt.Println(places<Wave>());
    fmt.Println(places<Phase>());
    var (ᴛ1, ᴛ2) = pair<complex64>();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = pair<Phase>();
    fmt.Println(ᴛ3, ᴛ4);

    fmt.Println(named<complex64>());
    fmt.Println(named<complex128>());
    fmt.Println(named<Wave>());
    fmt.Println(named<Phase>());
    fmt.Println(wide<nint>(1), wide((uint8)254), wide((complex64)1F.i()), wide((Phase)1D.i()), small<int8>(), small<complex64>(), small<Wave>());

    var evalᴛ1 = @new<Acc<complex128>>().Add((complex128)4D);
    var evalᴛ2 = evalᴛ1.Add(8D.i());
    var evalᴛ3 = @new<Acc<Wave>>().Add((Wave)2F);
    var evalᴛ4 = @new<Acc<float64>>().Add((float64)8D);
    var evalᴛ5 = evalᴛ4.Add((float64)0D);
    var evalᴛ6 = evalᴛ5.Add((float64)2D);
    fmt.Println(evalᴛ2.total, evalᴛ3.total, evalᴛ6.total);
    fmt.Println(boxed<complex64>(), boxed<complex128>(), boxed<Wave>(), boxed<Phase>());
    fmt.Println(holds<complex128>(complex(1D, 0D)), holds<complex128>((nint)1), holds<Phase>((Phase)1D), holds<Phase>(complex(1D, 0D)), holds<complex64>(anyOf<complex64>()), holds<Wave>(anyOf<complex64>()));
    fmt.Printf("%T %T %T %T\n"u8, anyOf<complex64>(), anyOf<complex128>(), anyOf<Wave>(), anyOf<Phase>());
}

} // end main_package
