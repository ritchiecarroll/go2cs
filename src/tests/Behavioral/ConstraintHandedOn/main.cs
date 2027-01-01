namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using slices = slices_package;

partial class main_package {

partial struct id /*num:nint*/;
partial struct name /*@string*/;
partial struct temp /*num:float64*/;

internal static @string String(this id i) { return fmt.Sprintf("id%d"u8, (nint)i); }
internal static @string String(this name n) { return "n:"u8 + ((@string)n); }
internal static @string String(this temp t) { return fmt.Sprintf("%.1f°"u8, (float64)t); }

partial interface OrdStr<ΔT> /*operators = Sum, Comparable, Ordered*/ :
    fmt.Stringer
{
    //  Type constraints: cmp.Ordered
    // Derived operators: +, ==, !=, <, <=, >, >=
}

internal partial interface sorted_T<ΔT> /*dyn; operators = Sum, Comparable, Ordered*/ :
    fmt.Stringer
{
    //  Type constraints: cmp.Ordered
    // Derived operators: +, ==, !=, <, <=, >, >=
}

internal static partial @string /*s*/ sorted<T>(slice<T> xs)
    where T : sorted_T<T>, new()
{
    @string s = default;

    slices.Sort<slice<T>, T>(xs);
    foreach (var (_, x) in range(xs)) {
        s += x.String() + " "u8;
    }
    return s;
}
internal static partial (bool, bool, bool, @string) less<T>(T a, T b)
    where T : OrdStr<T>, new()
{
    return (a < b, a >= b, AreEqual(a, b), max(a, b).String());
}

partial struct Box<T>
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T v;
}

public static T Max<T>(this Box<T> b, T x)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return max(b.v, x); }

partial struct Str<T>
    where T : fmt.Stringer
{
    internal T v;
}

public static partial @string S<T>(this Str<T> s)
    where T : fmt.Stringer
{ return s.v.String(); }

internal static partial @string boxed<T>(T a, T b)
    where T : OrdStr<T>, new()
{ return new Box<T>(a).Max(b).String() + new Str<T>(b).S(); }

partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ :
    fmt.Stringer
{
    //  Type constraints: ~int | ~int64 | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
    new @string String();
}

internal static partial @string show<T>(T t)
    where T : fmt.Stringer
{ return "<"u8 + t.String() + ">"u8; }
internal static partial (T t, @string s) sum<T>(params variadic<T> xsʗp)
    where T : Num<T>, new()
{
    T t = builtin.GoZero<T>();
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    return (t, show(t) + new Str<T>(t).S() + t.String());
}
internal static (nint, bool) search<T>(slice<T> xs, T x)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return slices.BinarySearch(xs, x); }

partial struct Tree<K, V>
    where K : OrdStr<K>, new()
{
    internal ж<Tree<K, V>> l, r;
    internal K k;
    internal V v;
}

public static ж<Tree<K, V>> Put<K, V>(this ж<Tree<K, V>> Ꮡt, K k, V v)
    where K : OrdStr<K>, new()
{
    v = v.ΔCopy();
    ref var t = ref Ꮡt.DerefOrNull();

    if (Ꮡt == nil) {
        return Ꮡ(new Tree<K, V>(k: k, v: v.ΔCopy()));
    }
    nint c = cmp.Compare(k, t.k);
    switch (ᐧ) {
    case {} when c is < 0: {
        t.l = t.l.Put(k, v);
        break;
    }
    case {} when c is > 0: {
        t.r = t.r.Put(k, v);
        break;
    }
    default: {
        assign(ref t.v, v);
        break;
    }}

    return Ꮡt;
}
public static partial void Walk<K, V>(this ж<Tree<K, V>> Ꮡt, Action<K, V> f)
    where K : OrdStr<K>, new()
{
    ref var t = ref Ꮡt.DerefOrNull();

    if (Ꮡt != nil) {
        t.l.Walk(f);
        f(t.k, t.v);
        t.r.Walk(f);
    }
}

internal static void main() {
    ordered();
    merged();
    handed();
    inPlace();
}

internal static void ordered() {
    fmt.Println(sorted(slice<id>([3, 1, 2])), sorted(slice<name>([(@string)"b", (@string)"a"])), sorted(slice<temp>([2.5D, -1D])));
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4) = less((id)1, (id)2);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6, ᴛ7, ᴛ8) = less((name)(@string)"b", (name)(@string)"a");
    fmt.Println(ᴛ5, ᴛ6, ᴛ7, ᴛ8);
    fmt.Println(boxed((id)4, (id)5), boxed((name)(@string)"x", (name)(@string)"w"));
    var (ᴛ9, ᴛ10) = sum((id)1, (id)2);
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = sum((temp)1.5D, (temp)2D);
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14) = search(slice<id>([1, 3, 5]), (id)3);
    fmt.Println(ᴛ13, ᴛ14);
    ж<Tree<name, nint>> t = default;
    foreach (var (i, k) in range(slice<name>([(@string)"m", (@string)"c", (@string)"z", (@string)"c"]))) {
        t = t.Put(k, i);
    }
    t.Walk([GoFunc("ordered.func1")] (name k, nint v) => {
        fmt.Print(k, "=", v, " ");
    });
    fmt.Println();
    equal();
}

} // end main_package
