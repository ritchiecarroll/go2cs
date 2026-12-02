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

internal static K apply<K, T>(T v, K k)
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

internal static K run<K, T>(this holder<K, T> h)
    where T : into<K>
{ return h.v.Into(h.k); }

partial interface lesser<T> {
    bool Less(T _);
}

partial struct Age /*num:nint*/;

public static bool Less(this Age a, Age b) { return a < b; }

internal static T minOf<T>(T a, T b)
    where T : lesser<T>
{
    if (b.Less(a)) {
        return b;
    }
    return a;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string abcˢ = "abc"u8;
private static readonly @string helloˢ = "hello"u8;

internal static void main() {
    fmt.Println(apply<nint, Name>((Name)(@string)abcˢ, 2), apply(new Pair("<", ">"), (@string)"x"));
    fmt.Println(new holder<nint, Name>((Name)(@string)helloˢ, 1).run());
    fmt.Println(minOf((Age)5, (Age)3));
}

} // end main_package
