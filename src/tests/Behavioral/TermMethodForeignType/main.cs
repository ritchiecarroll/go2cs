namespace go;

using fmt = fmt_package;
using time = time_package;
using kinds = TermMethodForeignType.kinds_package;
using lib = TermMethodForeignType.lib_package;
using TermMethodForeignType;

partial class main_package {

partial struct wait /*num:int64*/;

internal static @string String(this wait w) { return fmt.Sprint("wait", (int64)w); }

partial struct own /*num:int64*/;

internal static @string Name(this own o) { return fmt.Sprint("own", (int64)o); }

internal static nint Count(this own o) { return (nint)o + 2; }

internal static own Next(this own o, own p) { return o * 10 - p; }

partial interface Stringish<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string hours<T, TΔStringish>(T v)
    where T : /* interface{~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔStringish : struct, StringishΔshape<T>
{ return TΔStringish.String(v) + fmt.Sprint(v + builtin.ConvertToType<T>(1), (int64)builtin.ConvertToUInt64<T>(v)); }

internal partial interface inPlace_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: time.Duration | time.Month
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string inPlace<T, TΔinPlace_T>(T v)
    where T : /* interface{time.Duration | time.Month} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔinPlace_T : struct, inPlace_TΔshape<T>
{
    return TΔinPlace_T.String(v) + fmt.Sprint(v + builtin.ConvertToType<T>(1), (int64)builtin.ConvertToUInt64<T>(v), v > builtin.ConvertToType<T>(3));
}

partial struct column<T, TΔinPlace_T>
    where T : /* interface{time.Duration | time.Month} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔinPlace_T : struct, inPlace_TΔshape<T>
{
    internal slice<T> v;
}

internal static partial @string text<T, TΔinPlace_T>(this column<T, TΔinPlace_T> c, nint i)
    where T : /* interface{time.Duration | time.Month} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔinPlace_T : struct, inPlace_TΔshape<T>
{ return inPlace<T, TΔinPlace_T>(c.v[i]); }

internal partial interface forward_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

internal static @string forward<T, TΔforward_T, TΔlibꓸShown_T>(T v)
    where T : /* interface{~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔforward_T : struct, forward_TΔshape<T>
    where TΔlibꓸShown_T : struct, lib.Shown_TΔshape<T>
{
    return lib.Shown<T, TΔlibꓸShown_T>(v) + lib.Unused(v) + fmt.Sprint(v > builtin.ConvertToType<T>(1), (int64)builtin.ConvertToUInt64<T>(v) / 86400);
}

internal partial interface run_T<T> /*dyn*/ {
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string Name();
    nint Count();
    T Next(T _);
}

internal static void run<T, TΔrun_T, TΔlibꓸBest_T, TΔlibꓸPair_T, TΔlibꓸSet_K, TΔlibꓸcounted>(T a, T b)
    where T : /* interface{~int | ~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔrun_T : struct, run_TΔshape<T, T>
    where TΔlibꓸBest_T : struct, lib.Best_TΔshape<T>
    where TΔlibꓸPair_T : struct, lib.Pair_TΔshape<T, T>
    where TΔlibꓸSet_K : struct, lib.Set_KΔshape<T>
    where TΔlibꓸcounted : struct, lib.countedΔshape<T>
{
    var p = new lib.Pair<T, TΔlibꓸPair_T>(A: a, B: b);
    fmt.Println(p.Sum(), p.Text());

    lib.Tally<T, TΔlibꓸcounted> t = default;
    t.Add(a);
    t.Add(b);
    fmt.Println(t.Total());

    var (r, n) = lib.Best<T, TΔlibꓸBest_T>(a, b);
    fmt.Println(r, n, lib.BestOf<T, TΔlibꓸcounted>(a, b, a));

    var s = new lib.Set<T, T, TΔlibꓸSet_K, TΔlibꓸcounted>(new map<T, T>{});
    s.Put(a, b);
    fmt.Println(s.Text(a));
    fmt.Printf("%T %v\n"u8, a, AreEqual(((any)a), ((any)b)));
}

internal static partial void main() {
    fmt.Println(hours<time.Duration, timeꓸDurationᴠStringishΔshape>((time.Duration)(3000000000L)), hours<wait, StringishΔshapeOf<wait>>((wait)5));
    fmt.Println(inPlace<time.Duration, timeꓸDurationᴠinPlace_TΔshape>(time.Second), new column<time.Month, timeꓸMonthᴠinPlace_TΔshape>([1, 5]).text(1));

    var (a, b) = (lib.NewDate32(1, 2), lib.NewDate64(3, 4));
    fmt.Println(a.ValueStr(1), a.Sum(), a.Value(0), b.ValueStr(0), b.Sum());

    var d = lib.NewDecimal128(kinds.NewDec128(4), kinds.NewDec128(5));
    var e = lib.NewDecimal32(6, 7);
    var evalᴛ1 = d.Total();
    var evalᴛ2 = e.Total();
    var evalᴛ3 = lib.Equal(d.OrTypedNil(), d.OrTypedNil());
    var evalᴛ4 = lib.NewDecimal32(6, 8);
    var evalᴛ5 = lib.Equal(e, evalᴛ4);
    fmt.Println(d.OrTypedNil(), evalᴛ1, e, evalᴛ2, evalᴛ3, evalᴛ5);

    var builder = lib.NewDec128Builder();
    builder.Append(kinds.NewDec128(9));

    foreach (var (_, bΔ1) in range(slice<lib.Builder>([new lib_Dec128BuilderжBuilder(builder), new lib_Dec128BuilderᴠBuilder(builder.Value)]))) {
        bΔ1.Retain();
        fmt.Println(bΔ1.Len(), bΔ1.Text());
    }

    fmt.Println(lib.Shown<time.Duration, lib.Shown_TΔshapeDyn<time.Duration>>((time.Duration)(3000000000L)), lib.Shown<wait, lib.Shown_TΔshapeDyn<wait>>((wait)7200), lib.Unused(time.Hour), lib.Unused((wait)1));
    fmt.Println(forward<time.Duration, timeꓸDurationᴠforward_TΔshape, lib.Shown_TΔshapeDyn<time.Duration>>(time.Minute), forward<wait, forward_TΔshapeOf<wait>, lib.Shown_TΔshapeDyn<wait>>((wait)9));
    fmt.Println(lib.Bytes<kinds.Tag, lib.Bytes_TΔshapeDyn<kinds.Tag>>((kinds.Tag)(@string)"x"), lib.Items<kinds.List, nint, lib.Items_SΔshapeDyn<kinds.List>>(new kinds.List(new nint[]{4, 5}.slice())), lib.Keys<kinds.Set, @string, nint, lib.Keys_MΔshapeDyn<kinds.Set>>(new kinds.Set(new map<@string, nint>{["a"] = 1}), (@string)"a"), lib.Third<kinds.Vec, lib.Third_AΔshapeDyn<kinds.Vec>>(new kinds.Vec(new nint[]{7, 8, 9}.array())));

    run<kinds.K, kindsꓸKᴠrun_TΔshape, lib.Best_TΔshapeDyn<kinds.K>, lib.Pair_TΔshapeDyn<kinds.K, kinds.K>, lib.Set_KΔshapeDyn<kinds.K>, lib.countedΔshapeDyn<kinds.K>>((kinds.K)3, (kinds.K)4);
    run<own, run_TΔshapeOf<own, own>, lib.Best_TΔshapeDyn<own>, lib.Pair_TΔshapeDyn<own, own>, lib.Set_KΔshapeDyn<own>, lib.countedΔshapeDyn<own>>((own)5, (own)4);

    var f = lib.Best<kinds.K, lib.Best_TΔshapeDyn<kinds.K>>;
    var (ᴛ1, ᴛ2) = f(1, 2);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(lib.BestOf<own, lib.countedΔshapeDyn<own>>((own)3, (own)9), lib.BestOf<kinds.K, lib.countedΔshapeDyn<kinds.K>>());
}

} // end main_package
