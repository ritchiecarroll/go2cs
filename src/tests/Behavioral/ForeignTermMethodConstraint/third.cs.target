namespace go;

using fmt = fmt_package;
using arr = ForeignTermMethodConstraint.arr_package;
using dec = ForeignTermMethodConstraint.dec_package;
using num = ForeignTermMethodConstraint.num_package;
using ForeignTermMethodConstraint;

partial class main_package {

partial interface column_T<T> /*dyn*/ :
    dec.Number<T>
{
    //  Type constraints: dec.Wides
    // Derived operators: none
}

partial struct column<T, TΔcolumn_T>
    where T : /* dec.Wides = D32 | Wide */ new()
    where TΔcolumn_T : struct, column_TΔshape<T, T>
{
    internal slice<T> values;
    internal int32 scale;
}

internal static partial T Sum<T, TΔcolumn_T>(this ref column<T, TΔcolumn_T> c)
    where T : /* dec.Wides = D32 | Wide */ new()
    where TΔcolumn_T : struct, column_TΔshape<T, T>
{
    T sum = builtin.GoZero<T>();
    foreach (var (_, v) in range(c.values)) {
        sum = TΔcolumn_T.Add(sum, v);
    }
    return sum;
}

internal static partial @string Text<T, TΔcolumn_T>(this ref column<T, TΔcolumn_T> c, nint i)
    where T : /* dec.Wides = D32 | Wide */ new()
    where TΔcolumn_T : struct, column_TΔshape<T, T>
{ return TΔcolumn_T.ΔToString(c.values[i], c.scale); }

partial interface days_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: num.Day | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string Text();
}

partial struct days<T, TΔdays_T>
    where T : /* interface{ForeignTermMethodConstraint/num.Day | ~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔdays_T : struct, days_TΔshape<T>
{
    internal slice<T> values;
}

partial struct stamp /*num:int64*/;

internal static @string Text(this stamp s) { return fmt.Sprint("stamp ", (int64)s); }

internal static partial slice<@string> /*all*/ All<T, TΔdays_T>(this days<T, TΔdays_T> d)
    where T : /* interface{ForeignTermMethodConstraint/num.Day | ~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔdays_T : struct, days_TΔshape<T>
{
    slice<@string> all = default;

    foreach (var (_, v) in range(d.values)) {
        all = append(all, TΔdays_T.Text(v));
    }
    return all;
}

internal partial interface apply_type<T> /*dyn*/ :
    dec.Number<T>
{
    //  Type constraints: dec.Wides
    // Derived operators: none
}

internal static partial T apply<T, TΔcolumn_T>(T a, params variadic<T> bsʗp)
    where T : /* dec.Wides = D32 | Wide */ new()
    where TΔcolumn_T : struct, column_TΔshape<T, T>
{
    var bs = bsʗp.sslice();
    a = a.ΔCopy();

    var aʗ1 = a.ΔReceiver();
    var add = [GoWrapper("apply[...].func1")] (T p1) => TΔcolumn_T.Add(aʗ1, p1);
    foreach (var (_, vᴛ1) in range(bs)) {
        var b = vᴛ1.ΔCopy();

        add(b);
        a = ((Func<T, T, T>)([GoWrapper("apply[...].T.Add")] (p0, p1) => TΔcolumn_T.Add(p0, p1)))(a, b);
    }
    return a;
}

internal static partial (T sum, @string text) total<T, TΔdays_T>(params variadic<T> valuesʗp)
    where T : /* interface{ForeignTermMethodConstraint/num.Day | ~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔdays_T : struct, days_TΔshape<T>
{
    T sum = builtin.GoZero<T>();
    var values = valuesʗp.sslice();

    foreach (var (_, v) in range(values)) {
        if (v > sum) {
            sum += v * builtin.ConvertToType<T>(2);
        }
    }
    return (sum, TΔdays_T.Text(sum) + fmt.Sprint((int64)builtin.ConvertToUInt64<T>(sum) + 1));
}

partial interface texter<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: num.Day | stamp
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string Text();
}

partial struct shelf<T, TΔtexter>
    where T : /* interface{ForeignTermMethodConstraint/num.Day | ForeignTermMethodConstraint.stamp} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔtexter : struct, texterΔshape<T>
{
    internal map<T, @string> items;
}

internal static partial void Put<T, TΔtexter>(this ref shelf<T, TΔtexter> s, T v)
    where T : /* interface{ForeignTermMethodConstraint/num.Day | ForeignTermMethodConstraint.stamp} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔtexter : struct, texterΔshape<T>
{
    var evalᴛ1 = TΔtexter.Text(v);
    s.items[v] = evalᴛ1;
}

internal static bool Has<T, TΔtexter>(this ref shelf<T, TΔtexter> s, T v)
    where T : /* interface{ForeignTermMethodConstraint/num.Day | ForeignTermMethodConstraint.stamp} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔtexter : struct, texterΔshape<T>
{
    var (_, ok) = s.items[v, ꟷ];
    return ok && AreEqual(v, v + builtin.ConvertToType<T>(0));
}

internal static partial void third() {
    var (ᴛ1, ᴛ2) = total<num.Day, numꓸDayᴠdays_TΔshape>(1, 2, 3);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = total<stamp, days_TΔshapeOf<stamp>>((stamp)3, (stamp)9);
    fmt.Println(ᴛ3, ᴛ4);
    var (s, d) = (new shelf<stamp, texterΔshapeOf<stamp>>(new map<stamp, @string>{}), new shelf<num.Day, numꓸDayᴠtexterΔshape>(new map<num.Day, @string>{}));
    s.Put((stamp)4);
    d.Put((num.Day)5);
    var evalᴛ1 = s.Has((stamp)4);
    var evalᴛ2 = d.Has((num.Day)4);
    fmt.Println(s, d, evalᴛ1, evalᴛ2);
    var a = Ꮡ(new column<dec.D32, decꓸD32ᴠcolumn_TΔshape>([1, 2, 3], 2));
    var b = Ꮡ(new column<num.Num, numꓸNumᴠcolumn_TΔshape>(slice<num.Num>([num.New(10), num.New(20)]), 3));
    var c = new column<num.Num, numꓸNumᴠcolumn_TΔshape>(slice<num.Num>([num.New(7)]), 0);
    fmt.Println(a.Sum(), a.Text(1), b.Sum(), b.Text(0), c.Text(0));
    fmt.Println(new days<num.Day, numꓸDayᴠdays_TΔshape>([4, 5]).All(), new days<stamp, days_TΔshapeOf<stamp>>([6]).All());
    fmt.Println(dec.Max<dec.D32, dec.Max_TΔshapeOf<dec.D32, dec.D32>>((dec.D32)4, (dec.D32)3), dec.Max<num.Num, dec.Max_TΔshapeDyn<num.Num, num.Num>>(num.New(1), num.New(2)), apply<num.Num, numꓸNumᴠcolumn_TΔshape>(num.New(1), num.New(5)), apply<dec.D32, decꓸD32ᴠcolumn_TΔshape>((dec.D32)1, (dec.D32)2, (dec.D32)3));
    fmt.Println(dec.Print<dec.D32, dec.PrintedΔshapeOf<dec.D32>>((dec.D32)1), dec.PrintTwice<num.Num, dec.PrintedΔshapeDyn<num.Num>>(num.New(2)), dec.PrintTwice<dec.D32, dec.PrintedΔshapeOf<dec.D32>>((dec.D32)3), dec.Keep(num.New(4)), dec.Keep((dec.D32)5));
    var days = arr.NewDays(1, 2);
    fmt.Println(days.Text(), days.At(1), arr.NewWeeks(new num.Week(1, 2)).Text());
    var built = arr.NewDayBuilder();
    built.Append((num.Day)3);
    fmt.Println(built.Last(), built.Text() == ""u8);
}

} // end main_package
