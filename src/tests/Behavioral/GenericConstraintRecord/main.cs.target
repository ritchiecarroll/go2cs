namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface into<K> {
    K Into(K _);
}

partial struct Name /*@string*/;

public static nint Into(this Name n, nint k) { return len(n) + k; }

partial struct Pair {
    internal @string a, b;
}

public static @string Into(this Pair p, @string k) { return p.a + k + p.b; }

internal static partial K apply<K, T>(T v, K k)
    where T : into<K>
{
    return v.Into(k);
}

partial struct holder<K, T>
    where T : into<K>
{
    internal T v;
    internal K k;
}

internal static partial K run<K, T>(this holder<K, T> h)
    where T : into<K>
{ return h.v.Into(h.k); }

partial interface lesser<T> {
    bool Less(T _);
}

partial struct Age /*num:nint*/;

public static bool Less(this Age a, Age b) { return a < b; }

internal static partial T minOf<T>(T a, T b)
    where T : lesser<T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (b.Less(a)) {
        return b;
    }
    return a;
}

partial interface pairer<T, U> {
    nint With(U _);
}

partial interface pairerI<T, U> {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    nint With(U _);
}

partial struct Rank /*num:nint*/;

public static nint With(this Rank r, @string u) { return (nint)r + len(u); }

internal static partial nint pair<T, U>(T t, U u)
    where T : pairer<T, U>
{ return t.With(u); }

internal static partial nint pairI<T, U>(T t, U u)
    where T : pairerI<T, U>, IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t.With(u); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string abcˢ = "abc"u8;
private static readonly @string helloˢ = "hello"u8;

internal static void main() {
    fmt.Println(apply<nint, Name>((Name)(@string)abcˢ, 2), apply(new Pair("<", ">"), (@string)"x"));
    fmt.Println(new holder<nint, Name>((Name)(@string)helloˢ, 1).run());
    fmt.Println(minOf((Age)5, (Age)3));
    fmt.Println(pair((Rank)1, (@string)"z"), pairI((Rank)1, (@string)"z"));
}

} // end main_package
