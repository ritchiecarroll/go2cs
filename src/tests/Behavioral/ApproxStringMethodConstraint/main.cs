namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Mode /*@string*/;

public static @string String(this Mode m) { return "mode:"u8 + ((@string)m); }

partial interface Stringer<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string show<T>(T t)
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return t.String() + "/"u8 + t.ToGoString(); }

internal partial interface inline_T<ΔT> /*dyn; operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string inline<T>(T t)
    where T : inline_T<T>, IByteSeq<T, byte>, new()
{
    return t.String() + "|"u8 + t.ToGoString();
}

internal static T join<T>(T a, T b)
    where T : /* interface{~string} */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a + b; }

internal static bool less<T>(T a, T b)
    where T : /* interface{~string} */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a < b; }

internal static (nint, byte, T) first<T>(T t)
    where T : /* interface{~string} */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (len(t), t[0], t[1..]); }

internal static slice<byte> bytesOf<T>(T t)
    where T : /* interface{~string} */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t.ToSlice(); }

partial struct Level /*num:nint*/;

public static @string String(this Level l) { return fmt.Sprintf("level-%d"u8, (nint)l); }

partial interface Leveler<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string describe<T>(T t)
    where T : Leveler<T>, new()
{ return t.String() + fmt.Sprint((nint)builtin.ConvertToUInt64<T>(t) + 1); }

internal static T next<T>(T t)
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t + builtin.ConvertToType<T>(1); }

partial struct Ints /*[]nint*/;

public static nint Len(this Ints s) { return len(s); }

partial interface Lener<ΔT> {
    //  Type constraints: ~[]int
    // Derived operators: none
    nint Len();
}

internal static partial (nint, nint) sum<T>(T t)
    where T : Lener<T>, ISlice<nint>, ISupportMake<T>, ISliceWrap<T, nint>, new()
{
    nint n = 0;
    foreach (var (_, x) in range(t)) {
        n += x;
    }
    return (n, t.Len() + len(t) + t[0]);
}

partial struct Table /*map[@string, nint]*/;

public static @string Name(this Table t) { return "table"; }

partial interface Namer<ΔT> {
    //  Type constraints: ~map[string]int
    // Derived operators: none
    @string Name();
}

internal static partial @string get<T>(T t, @string k)
    where T : Namer<T>, IMap<@string, nint>, ISupportMake<T>, new()
{ return fmt.Sprint(t.Name(), t[k], len(t)); }

partial struct Text /*@string*/;

public static @string Kind(this Text t) { return "text"; }

partial interface Texty<ΔT> {
    //  Type constraints: ~string | ~[]byte
    // Derived operators: none
    @string Kind();
}

internal static partial @string size<T>(T t)
    where T : Texty<T>, IByteSeq<T, byte>, new()
{ return fmt.Sprint(t.Kind(), len(t), t[0]); }

partial struct Pair /*[2]nint*/;

public static bool Equal(this Pair p, Pair o) {
    p = p.Clone();
    o = o.Clone();

    return p == o;
}

internal partial interface oneSelf_T<T> /*dyn*/ {
    //  Type constraints: ~[2]int
    // Derived operators: none
    bool Equal(T _);
}

internal static partial bool oneSelf<T>(T a, T b)
    where T : oneSelf_T<T>, IArray<nint>, new()
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    return a.Equal(b) && a[0] == b[0];
}

partial interface equaler<T> {
    //  Type constraints: ~[2]int
    // Derived operators: none
    bool Equal(T _);
}

internal static partial bool namedSelf<T>(T a, T b)
    where T : equaler<T>, IArray<nint>, new()
{ return a.Equal(b); }

partial struct Rank /*num:nint*/;

public static bool Less(this Rank r, Rank o) { return r < o; }

partial interface lesser<T> {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    bool Less(T _);
}

internal static partial T top<T>(T a, T b)
    where T : lesser<T>, IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    if (a.Less(b) || a < b) {
        return b + builtin.ConvertToType<T>(1);
    }
    return a * builtin.ConvertToType<T>(2);
}

internal partial interface topInline_T<T> /*dyn*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    bool Less(T _);
}

internal static T topInline<T>(T a, T b)
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    if (a < b) {
        return b - a;
    }
    return a % builtin.ConvertToType<T>(3);
}

partial struct Word /*@string*/;

public static Word Join(this Word w, Word o) { return w + "-"u8 + o; }

partial interface joiner<T> {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    T Join(T _);
}

internal static partial (T, nint, bool) joinTwo<T>(T a, T b)
    where T : joiner<T>, IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (a.Join(b) + a, len(a + b), a < b); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string xyzˢ = "xyz"u8;

internal static void main() {
    fmt.Println(show((Mode)(@string)"on"), inline((Mode)(@string)"in"));
    fmt.Println(join((Mode)(@string)"a", (Mode)(@string)"b"), less((Mode)(@string)"a", (Mode)(@string)"b"), less((Mode)(@string)"b", (Mode)(@string)"a"));
    var (n, b, rest) = first((Mode)(@string)xyzˢ);
    fmt.Println(n, b, rest, bytesOf((Mode)(@string)"hi"));
    fmt.Println(describe((Level)2), next((Level)4), next((Level)4).String());
    var (ᴛ1, ᴛ2) = sum(new Ints(new nint[]{1, 2, 3}.slice()));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(get(new Table(new map<@string, nint>{["a"] = 4}), "a"), size((Text)(@string)xyzˢ));
    fmt.Println(oneSelf(new Pair(new nint[]{1, 2}.array()), new Pair(new nint[]{1, 2}.array())), namedSelf(new Pair(new nint[]{1, 2}.array()), new Pair(new nint[]{3, 4}.array())));
    fmt.Println(top((Rank)2, (Rank)4), top((Rank)5, (Rank)3), topInline((Rank)1, (Rank)7), topInline((Rank)8, (Rank)2));
    var (ᴛ3, ᴛ4, ᴛ5) = joinTwo((Word)(@string)"a", (Word)(@string)"b");
    fmt.Println(ᴛ3, ᴛ4, ᴛ5);
}

} // end main_package
