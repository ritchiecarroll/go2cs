global using IntGetter = go.main_package.Getter<nint>;
global using ShowAlias = go.main_package.Shower;

namespace go;

using fmt = fmt_package;
using strconv = strconv_package;

partial class main_package {

partial interface Getter<T> {
    T Get();
}
// type GA[T any] = Getter[T]

partial interface NumOf<T> {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
    T Scale(T _);
}
// type NA[T any] = NumOf[T]

partial interface SliceOf<E> {
    //  Type constraints: ~[]E
    // Derived operators: none
}
// type SA[E any] = SliceOf[E]
// type IntSlices = SliceOf[int]

partial interface Shower {
    @string Show();
}

partial interface NumShow<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: NumAlias
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
    @string Show();
}

partial interface NumShow2<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ :
    ShowAlias
{
    //  Type constraints: NumAlias
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial interface NumOrStr<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: NumAlias | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}
// type NumShowAlias = NumShow

partial interface CmpShow {
    @string Show();
}

partial struct Row /*[]nint*/;

partial struct box {
    internal nint v;
}

internal static nint Get(this box b) { return b.v; }

partial struct Deg /*num:nint*/;

public static @string Show(this Deg d) { return strconv.Itoa((nint)d) + "deg"u8; }

public static nint Scale(this Deg d, nint by) { return (nint)d * by; }

partial struct Name /*@string*/;

internal static partial nint get<G>(G g)
    where G : Getter<nint>
{ return g.Get() + 1; }

internal static partial nint get2<G>(G g)
    where G : IntGetter
{ return g.Get() + 2; }

internal static partial T getT<T, G>(G g)
    where G : Getter<T>
{ return g.Get(); }

internal static partial nint scale<N>(N n)
    where N : NumOf<nint>, IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return (n + builtin.ConvertToType<N>(1)).Scale(3); }

internal static E first<S, E>(S s)
    where S : /* SliceOf[E] */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return s[0].ΔCopy(); }

internal static nint total<S>(S s)
    where S : /* SliceOf[int] */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    nint t = 0;
    foreach (var (_, v) in range(s)) {
        t += v;
    }
    return t;
}

internal static partial @string bump<T>(T v)
    where T : NumShow<T>, new()
{ return (v + builtin.ConvertToType<T>(1)).Show(); }

internal static partial @string bump2<T>(T v)
    where T : NumShow2<T>, new()
{ return (v + builtin.ConvertToType<T>(2)).Show(); }

internal static partial @string bumpA<T>(T v)
    where T : NumShow<T>, new()
{ return (v + builtin.ConvertToType<T>(3)).Show(); }

internal static T plus<T>(T a, T b)
    where T : /* NumOrStr */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a + b; }

internal static T inl<T>(T a, T b)
    where T : /* interface{ConstraintAliases.NumAlias} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a * b; }

internal partial interface inlM_T<ΔT> /*dyn; operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: NumAlias
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
    @string Show();
}

internal static partial @string inlM<T>(T v)
    where T : inlM_T<T>, new()
{
    return (v + builtin.ConvertToType<T>(4)).Show();
}

internal static T inlU<T>(T a, T b)
    where T : /* ConstraintAliases.NumAlias | ~string */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a + b; }

internal static partial @string eqShow<T>(T a, T b)
    where T : CmpShow
{
    b = b.ΔCopy();

    if (AreEqual(a, b)) {
        return "eq "u8 + a.Show();
    }
    return "ne "u8 + b.Show();
}

internal static nint localAliases() {
    // type N = Number
    // type L = comparable
    return 2;
}

internal static void aliasFold() {
    Getter<nint> g = new box(20);
    IntGetter h = g;
    fmt.Println("alias fold", get(new box(6)), get2(new box(6)), get2(h), getT<nint, box>(new box(7)), scale((Deg)4), first<Row, nint>(new Row(new nint[]{4, 5}.slice())), total(new Row(new nint[]{1, 2, 3}.slice())));
    fmt.Println("alias fold", bump((Deg)1), bump2((Deg)1), bumpA((Deg)1), plus<nint>(1, 2), plus((@string)"a", (@string)"b"), plus((Name)(@string)"x", (Name)(@string)"y"), plus(1.5D, (float64)1D));
    fmt.Println("alias fold", inl<nint>(3, 4), inl(1.5D, (float64)2D), inlM((Deg)1), inlU<nint>(2, 3), inlU((@string)"p", (@string)"q"), eqShow((Deg)2, (Deg)2), eqShow((Deg)2, (Deg)3), localAliases());
}

} // end main_package
