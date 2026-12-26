namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using strings = strings_package;
using time = time_package;

partial class main_package {

partial struct label /*@string*/;

internal static @string String(this label l) { return "label("u8 + ((@string)l) + ")"u8; }

partial struct box<T>
    where T : fmt.Stringer
{
    internal T v;
}

internal static partial @string Show⁔<T>(/*this*/ box<T> b)
    where T : fmt.Stringer
{ return "box:"u8 + b.v.String(); }

public static @string Show(@string s) { return "fn:"u8 + s; }

internal static void Reset⁔<T>(/*this*/ ref box<T> b, T v)
    where T : fmt.Stringer
{ global::go.golib.GoValueAssign.CopyInto(ref b.v, v); }

public static @string Reset() { return "reset"; }

partial struct pair<T>
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T a, b;
}

internal static T Max⁔<T>(/*this*/ pair<T> p)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return max(p.a, p.b); }

public static nint Max(nint a, nint b) { return max(a, b); }

partial struct span<T>
    where T : /* interface{~int32 | time.Duration} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T v;
}

internal static T Twice⁔<T>(/*this*/ span<T> s)
    where T : /* interface{~int32 | time.Duration} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return s.v * builtin.ConvertToType<T>(2); }

public static nint Twice(nint n) { return n * 2; }

partial interface keyed_T /*dyn*/ :
    fmt.Stringer
{
}

partial struct keyed<T>
    where T : keyed_T
{
    internal T v;
}

internal static bool Same⁔<T>(/*this*/ keyed<T> k, T o)
    where T : keyed_T
{ return AreEqual(k.v, o); }

public static bool Same() { return true; }

partial interface joiner_T /*dyn*/ {
    void Join(ж<strings.Builder> sb);
}

partial struct joiner<T>
    where T : joiner_T
{
    internal T v;
}

internal static partial @string Build⁔<T>(/*this*/ joiner<T> j)
    where T : joiner_T
{
    ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);
    j.v.Join(Ꮡsb);
    return sb.String();
}

public static @string Build() { return "build"; }

partial struct part /*@string*/;

internal static void Join(this part p, ж<strings.Builder> sb) { sb.WriteString("<"u8 + ((@string)p) + ">"u8); }

internal static void main() {
    var b = new box<label>(v: (@string)"a");
    fmt.Println(b.Show(), Show("x"));
    b.Reset((label)((@string)"b"));
    fmt.Println(b.Show(), Reset());

    fmt.Println(new pair<nint>(3, 7).Max(), new pair<@string>("q", "p").Max(), Max(1, 2));

    fmt.Println(new span<time.Duration>(time.Second).Twice(), new span<int32>(21).Twice(), Twice(4));

    var k = new keyed<label>(v: (@string)"k");
    fmt.Println(k.Same((label)((@string)"k")), k.Same((label)((@string)"j")), Same());

    fmt.Println(new joiner<part>((@string)"p").Build(), Build());
}

} // end main_package
