global using Date64 = go.TermMethodForeignType.lib_package.dateArray<go.TermMethodForeignType.kinds_package.Date64, go.TermMethodForeignType.lib_package.dateArray_TΔshapeDyn<go.TermMethodForeignType.kinds_package.Date64>>;
global using Decimal128 = go.TermMethodForeignType.lib_package.baseDecimal<go.TermMethodForeignType.kinds_package.Dec128, go.TermMethodForeignType.lib_package.baseDecimal_TΔshapeDyn<go.TermMethodForeignType.kinds_package.Dec128, go.TermMethodForeignType.kinds_package.Dec128>>;

namespace go.TermMethodForeignType;

using fmt = fmt_package;
using kinds = go.TermMethodForeignType.kinds_package;
using go.TermMethodForeignType;
using ꓸꓸꓸkindsꓸDate32 = variadic<go.TermMethodForeignType.kinds_package.Date32>;
using ꓸꓸꓸkindsꓸDate64 = variadic<go.TermMethodForeignType.kinds_package.Date64>;
using ꓸꓸꓸkindsꓸDec128 = variadic<go.TermMethodForeignType.kinds_package.Dec128>;
using ꓸꓸꓸkindsꓸDec32 = variadic<go.TermMethodForeignType.kinds_package.Dec32>;

partial class lib_package {

public partial interface dateArray_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: kinds.Date32 | kinds.Date64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string Text();
}

public partial struct dateArray<T, TΔdateArray_T>
    where T : /* interface{TermMethodForeignType/kinds.Date32 | TermMethodForeignType/kinds.Date64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔdateArray_T : struct, dateArray_TΔshape<T>
{
    internal slice<T> values;
}

internal static T Value⁔<T, TΔdateArray_T>(/*this*/ ref dateArray<T, TΔdateArray_T> a, nint i)
    where T : /* interface{TermMethodForeignType/kinds.Date32 | TermMethodForeignType/kinds.Date64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔdateArray_T : struct, dateArray_TΔshape<T>
{ return a.values[i]; }

internal static partial @string ValueStr⁔<T, TΔdateArray_T>(/*this*/ ref dateArray<T, TΔdateArray_T> a, nint i)
    where T : /* interface{TermMethodForeignType/kinds.Date32 | TermMethodForeignType/kinds.Date64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔdateArray_T : struct, dateArray_TΔshape<T>
{ return TΔdateArray_T.Text(a.values[i]); }

internal static T /*s*/ Sum⁔<T, TΔdateArray_T>(/*this*/ ref dateArray<T, TΔdateArray_T> a)
    where T : /* interface{TermMethodForeignType/kinds.Date32 | TermMethodForeignType/kinds.Date64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔdateArray_T : struct, dateArray_TΔshape<T>
{
    T s = builtin.GoZero<T>();

    foreach (var (_, v) in range(a.values)) {
        s += v;
    }
    return s;
}

partial struct Date32 {
    /*embed*/ internal dateArray<TermMethodForeignType.kinds_package.Date32, dateArray_TΔshapeDyn<TermMethodForeignType.kinds_package.Date32>> dateArray;
}

public static ж<Date32> NewDate32(params ꓸꓸꓸkindsꓸDate32 vʗp) {
    var v = vʗp.slice();

    return Ꮡ(new Date32(new dateArray<kinds.Date32, dateArray_TΔshapeDyn<kinds.Date32>>(v)));
}

public static ж<Date64> NewDate64(params ꓸꓸꓸkindsꓸDate64 vʗp) {
    var v = vʗp.slice();

    return Ꮡ(new dateArray<kinds.Date64, dateArray_TΔshapeDyn<kinds.Date64>>(v));
}

public partial interface baseDecimal_T<T> /*dyn*/ :
    kinds.Num<T>
{
    //  Type constraints: kinds.Decimals
    // Derived operators: none
}

public partial struct baseDecimal<T, TΔbaseDecimal_T>
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{
    internal slice<T> values;
}

internal static ж<baseDecimal<T, TΔbaseDecimal_T>> newDecimal<T, TΔbaseDecimal_T>(slice<T> v)
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{
    var a = Ꮡ(new baseDecimal<T, TΔbaseDecimal_T>());
    a.values = v;
    return a;
}

internal static partial T /*t*/ Total⁔<T, TΔbaseDecimal_T>(/*this*/ ref baseDecimal<T, TΔbaseDecimal_T> a)
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{
    T t = builtin.GoZero<T>();

    foreach (var (_, v) in range(a.values)) {
        t = TΔbaseDecimal_T.Add(t, v);
    }
    return t;
}

internal static @string String⁔<T, TΔbaseDecimal_T>(/*this*/ ref baseDecimal<T, TΔbaseDecimal_T> a)
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{
    var evalᴛ1 = a.Total();
    return fmt.Sprint(a.values, (evalᴛ1).OrTypedNilOf());
}

public partial interface equal_type<T> /*dyn*/ :
    kinds.Num<T>
{
    //  Type constraints: kinds.Decimals
    // Derived operators: none
}

internal static partial bool equal<T, TΔbaseDecimal_T>(ref baseDecimal<T, TΔbaseDecimal_T> l, ref baseDecimal<T, TΔbaseDecimal_T> r)
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{
    foreach (var i in range(len(l.values))) {
        if (!AreEqual(l.values[i], r.values[i]) || TΔbaseDecimal_T.Less(l.values[i], r.values[i])) {
            return false;
        }
    }
    return true;
}

partial struct Decimal32 {
    /*embed*/ internal ж<baseDecimal<TermMethodForeignType.kinds_package.Dec32, baseDecimal_TΔshapeDyn<TermMethodForeignType.kinds_package.Dec32, TermMethodForeignType.kinds_package.Dec32>>> baseDecimal;
}

public static ж<Decimal128> NewDecimal128(params ꓸꓸꓸkindsꓸDec128 vʗp) {
    var v = vʗp.slice();

    return newDecimal<kinds.Dec128, baseDecimal_TΔshapeDyn<kinds.Dec128, kinds.Dec128>>(v);
}

public static Decimal32 NewDecimal32(params ꓸꓸꓸkindsꓸDec32 vʗp) {
    var v = vʗp.slice();

    return new Decimal32(newDecimal<kinds.Dec32, baseDecimal_TΔshapeDyn<kinds.Dec32, kinds.Dec32>>(v));
}

public static bool Equal(any l, any r) {
    switch (l.type()) {
    case ж<Decimal128> lΔ1: {
        return equal<kinds.Dec128, baseDecimal_TΔshapeDyn<kinds.Dec128, kinds.Dec128>>(ref (lΔ1).DerefOrNull(), ref (r._<ж<Decimal128>>()).DerefOrNull());
    }
    case Decimal32 lΔ1: {
        return equal<kinds.Dec32, baseDecimal_TΔshapeDyn<kinds.Dec32, kinds.Dec32>>(ref (lΔ1.baseDecimal).DerefOrNull(), ref (r._<Decimal32>().baseDecimal).DerefOrNull());
    }}
    return false;
}

partial struct builder {
    internal nint refs, length;
}

internal static void Retain⁔(/*this*/ ref builder b) { b.refs++; }

internal static nint Len⁔(/*this*/ ref builder b) { return b.length; }

partial struct baseBuilder<T, TΔbaseDecimal_T>
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{
    /*embed*/ internal builder builder;
    internal T sum;
}

internal static partial void Append⁔<T, TΔbaseDecimal_T>(/*this*/ ref baseBuilder<T, TΔbaseDecimal_T> b, T v)
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{
    assign(ref b.sum, TΔbaseDecimal_T.Add(b.sum, v));
    b.length++;
}

internal static partial @string Text⁔<T, TΔbaseDecimal_T>(/*this*/ ref baseBuilder<T, TΔbaseDecimal_T> b)
    where T : /* kinds.Decimals = Dec32 | Dec128 */ new()
    where TΔbaseDecimal_T : struct, baseDecimal_TΔshape<T, T>
{ return TΔbaseDecimal_T.String(b.sum) + fmt.Sprint(b.refs); }

partial struct Dec128Builder {
    /*embed*/ internal ж<baseBuilder<TermMethodForeignType.kinds_package.Dec128, baseDecimal_TΔshapeDyn<TermMethodForeignType.kinds_package.Dec128, TermMethodForeignType.kinds_package.Dec128>>> baseBuilder;
}

public static ж<Dec128Builder> NewDec128Builder() { return Ꮡ(new Dec128Builder(Ꮡ(new baseBuilder<kinds.Dec128, baseDecimal_TΔshapeDyn<kinds.Dec128, kinds.Dec128>>()))); }

partial interface Builder {
    void Retain();
    nint Len();
    @string Text();
}

public partial interface Shown_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    fmt.Stringer
{
    //  Type constraints: ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

public static partial @string Shown<T, TΔShown_T>(T v)
    where T : /* interface{~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔShown_T : struct, Shown_TΔshape<T>
{
    return TΔShown_T.String(v) + fmt.Sprintf(" %T %v"u8, v, v / builtin.ConvertToType<T>(3600) + builtin.ConvertToType<T>(1) > builtin.ConvertToType<T>(2));
}

public static @string Unused<T>(T v)
    where T : /* interface{~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return fmt.Sprintf("%s %T %v"u8, v, v, v / builtin.ConvertToType<T>(3600) + builtin.ConvertToType<T>(1) > builtin.ConvertToType<T>(2));
}

public partial interface Bytes_T<ΔT> /*dyn*/ {
    //  Type constraints: ~string | ~[]byte
    // Derived operators: none
    @string Name();
}

public static partial @string Bytes<T, TΔBytes_T>(T v)
    where T : /* interface{~string | ~[]byte} */ IByteSeq<T, byte>, new()
    where TΔBytes_T : struct, Bytes_TΔshape<T>
{
    return fmt.Sprint(TΔBytes_T.Name(v), len(v), v[0]);
}

public partial interface Items_S<ΔT> /*dyn*/ {
    //  Type constraints: ~[]E
    // Derived operators: none
    @string Name();
}

public static partial @string Items<S, E, SΔItems_S>(S s)
    where S : /* interface{~[]E} */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where SΔItems_S : struct, Items_SΔshape<S>
{
    @string n = SΔItems_S.Name(s);
    foreach (var (i, vᴛ1) in range(s)) {
        var e = vᴛ1.ΔCopy();

        n += fmt.Sprint(" ", i, (e).OrTypedNilOf());
    }
    return n + fmt.Sprint(len(builtin.subslice<S, E>(s, 1)), len(append(s, s[0].ΔCopy())));
}

public partial interface Keys_M<ΔT> /*dyn*/ {
    //  Type constraints: ~map[K]V
    // Derived operators: none
    @string Name();
}

public static partial @string Keys<M, K, V, MΔKeys_M>(M m, K k)
    where M : /* interface{~map[K]V} */ IMap<K, V>, ISupportMake<M>, new()
    where MΔKeys_M : struct, Keys_MΔshape<M>
{
    var (_, ok) = m[k, ꟷ];
    return fmt.Sprint(MΔKeys_M.Name(m), len(m), ok);
}

public partial interface Third_A<ΔT> /*dyn*/ {
    //  Type constraints: ~[3]int
    // Derived operators: none
    @string Name();
}

public static partial @string Third<A, AΔThird_A>(A a)
    where A : /* interface{~[3]int} */ IArray<nint>, new()
    where AΔThird_A : struct, Third_AΔshape<A>
{
    a = a.ΔCopy();

    return fmt.Sprint(AΔThird_A.Name(a), a[2], len(a));
}

public partial interface named {
    @string Name();
}

partial interface whole<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

public partial interface counted<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    named
{
    //  Type constraints: whole
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    nint Count();
}

public partial interface Pair_T<T> /*dyn*/ :
    named
{
    //  Type constraints: whole
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    T Next(T _);
}

partial struct Pair<T, TΔPair_T>
    where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔPair_T : struct, Pair_TΔshape<T, T>
{
    public T A, B;
}

internal static partial T Sum⁔<T, TΔPair_T>(/*this*/ Pair<T, TΔPair_T> p)
    where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔPair_T : struct, Pair_TΔshape<T, T>
{ return TΔPair_T.Next(p.A, p.B) + builtin.ConvertToType<T>(1); }

internal static partial @string Text⁔<T, TΔPair_T>(/*this*/ Pair<T, TΔPair_T> p)
    where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔPair_T : struct, Pair_TΔshape<T, T>
{ return TΔPair_T.Name(p.A) + fmt.Sprint(p.A < p.B, AreEqual(p.A, p.B)); }

partial struct Tally<T, TΔcounted>
    where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔcounted : struct, countedΔshape<T>
{
    internal slice<T> all;
}

internal static void Add⁔<T, TΔcounted>(/*this*/ ref Tally<T, TΔcounted> t, T v)
    where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔcounted : struct, countedΔshape<T>
{ t.all = append(t.all, v); }

internal static partial T /*n*/ Total⁔<T, TΔcounted>(/*this*/ ref Tally<T, TΔcounted> t)
    where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔcounted : struct, countedΔshape<T>
{
    T n = builtin.GoZero<T>();

    foreach (var (_, v) in range(t.all)) {
        n += v * builtin.ConvertToType<T>(TΔcounted.Count(v));
    }
    return n;
}

public partial interface Best_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    named
{
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

public static partial (T, @string) Best<T, TΔBest_T>(T a, T b)
    where T : /* interface{~int | ~int64} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔBest_T : struct, Best_TΔshape<T>
{
    if (a > b) {
        return (a, TΔBest_T.Name(a));
    }
    return (b, TΔBest_T.Name(b));
}

public static T /*r*/ BestOf<T, TΔcounted>(params variadic<T> vsʗp)
    where T : /* whole */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔcounted : struct, countedΔshape<T>
{
    T r = builtin.GoZero<T>();
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        (r, _) = Best<T, Best_TΔshapeViacounted<T, TΔcounted>>(r, v);
    }
    return r;
}

public partial interface Set_K /*dyn*/ :
    named
{
}

partial struct Set<K, V, KΔSet_K, VΔcounted> /*map[K, V]*/
    where V : /* whole */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IModulusOperators<V, V, V>, IBitwiseOperators<V, V, V>, IShiftOperators<V, int, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
    where KΔSet_K : struct, Set_KΔshape<K>
    where VΔcounted : struct, countedΔshape<V>;

internal static void Put⁔<K, V, KΔSet_K, VΔcounted>(/*this*/ Set<K, V, KΔSet_K, VΔcounted> s, K k, V v)
    where V : /* whole */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IModulusOperators<V, V, V>, IBitwiseOperators<V, V, V>, IShiftOperators<V, int, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
    where KΔSet_K : struct, Set_KΔshape<K>
    where VΔcounted : struct, countedΔshape<V>
{
    k = k.ΔCopy();

    s[k] = v;
}

internal static partial @string Text⁔<K, V, KΔSet_K, VΔcounted>(/*this*/ Set<K, V, KΔSet_K, VΔcounted> s, K k)
    where V : /* whole */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IModulusOperators<V, V, V>, IBitwiseOperators<V, V, V>, IShiftOperators<V, int, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
    where KΔSet_K : struct, Set_KΔshape<K>
    where VΔcounted : struct, countedΔshape<V>
{
    k = k.ΔCopy();

    return KΔSet_K.Name(k) + VΔcounted.Name(s[k]);
}

} // end lib_package
