namespace go.ForeignValueConstraintBody;

using strings = strings_package;
using System.Runtime.CompilerServices;

partial class lib_package {

partial interface Stringer {
    @string String();
}

partial interface Keyed {
    @string String();
}

public static partial slice<B> Map<A, B>(slice<A> xs, Func<A, B> f) {
    var @out = new slice<B>(0, len(xs));
    foreach (var (_, x) in range(xs)) {
        @out = append(@out, f(x));
    }
    return @out;
}

internal static nint index<E>(slice<E> xs, E v) {
    foreach (var (i, x) in range(xs)) {
        if (AreEqual(x, v)) {
            return i;
        }
    }
    return -1;
}

public static partial slice<@string> Strings<T, TΔStringer>(params variadic<T> xsʗp)
    where TΔStringer : struct, StringerΔshape<T>
{
    var xs = xsʗp.slice();

    return Map(xs, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Strings[...].func1")] @string (T v) => TΔStringer.String(v));
}

public static partial @string Longest<T, TΔStringer>(slice<T> xs)
    where TΔStringer : struct, StringerΔshape<T>
{
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Longest[...].func1")] T longer(T a, T b) {
        a = a.ΔCopy();
        b = b.ΔCopy();
        if (len(TΔStringer.String(a)) >= len(TΔStringer.String(b))) {
            return a;
        }
        return b;
    }
    var best = xs[0].ΔCopy();
    foreach (var (_, x) in range(xs[1..])) {
        best = longer(best, x);
    }
    return TΔStringer.String(best);
}

public static partial nint Count<K, KΔKeyed>(params variadic<K> xsʗp)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    var xs = xsʗp.sslice();

    var seen = new map<K, bool>{};
    nint n = 0;
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (!seen[x] && KΔKeyed.String(x) != ""u8) {
            n++;
        }
        seen[x] = true;
    }
    return n;
}

public static partial (@string, nint) Most<K, KΔKeyed>(slice<K> xs)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    var counts = new map<K, nint>();
    K2 best = default;
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        counts[x]++;
        if (counts[x] > best.n) {
            best = new K2(KΔKeyed.String(x), counts[x]);
        }
    }
    return (best.name, best.n);
}

partial struct K2 {
    internal @string name;
    internal nint n;
}

public static partial @string Distinct<K, KΔKeyed>(slice<K> xs)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    var @out = new slice<K>(0, len(xs));
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (index(@out, x) < 0) {
            @out = append(@out, x.ΔCopy());
        }
    }
    slice<@string> names = default;
    foreach (var (_, x) in range(@out)) {
        names = append(names, KΔKeyed.String(x));
    }
    return strings.Join(names, ",");
}

public static partial K Last<K, KΔKeyed>(params variadic<K> xsʗp)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    var xs = xsʗp.sslice();

    slice<K> kept = default;
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (KΔKeyed.String(x) != ""u8) {
            kept = append(kept, x.ΔCopy());
        }
    }
    return kept[len(kept) - 1].ΔCopy();
}

public static @string Spelled<T, TΔStringer>(slice<T> xs)
    where TΔStringer : struct, StringerΔshape<T>
{
    return Longest<T, TΔStringer>(xs) + strings.Join(Strings<T, TΔStringer>(xs[0].ΔCopy()), ",");
}

partial interface Equaler<T> {
    bool Equal(T _);
}

public static partial nint IndexEqual<T, TΔEqualer>(slice<T> xs, T v)
    where TΔEqualer : struct, EqualerΔshape<T, T>
{
    v = v.ΔCopy();

    foreach (var i in range(len(xs))) {
        if (TΔEqualer.Equal(xs[i], v)) {
            return i;
        }
    }
    return -1;
}

partial struct ID /*num:nint*/;

internal static bool Equal⁔(/*this*/ ID i, ID o) { return i % 10 == o % 10; }

internal static @string String⁔(/*this*/ ID i) { return "id"u8 + strings.Repeat("+", (nint)i); }

partial struct Reading /*num:float64*/;

internal static @string String⁔(/*this*/ Reading r) { return "reading"; }

partial struct Point {
    public nint X, Y;
}

internal static @string String⁔(/*this*/ Point p) { return strings.Repeat("x", p.X) + strings.Repeat("y", p.Y); }

public delegate @string Namer();

internal static partial @string String⁔(/*this*/ Namer n) { return n(); }

partial struct Marks /*[]nint*/;

internal static @string String⁔(/*this*/ Marks m) { return strings.Repeat("m", len(m)); }

public delegate T Pipe<T>(T _);

internal static partial @string String⁔<T>(/*this*/ Pipe<T> p) {
    T zero = builtin.GoZero<T>();
    _ = p(zero);
    return "pipe";
}

} // end lib_package
