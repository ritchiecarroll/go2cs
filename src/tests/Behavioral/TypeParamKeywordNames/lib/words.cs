global using From = go.TypeParamKeywordNames.lib_package.Δfrom;
global using Rune = go.TypeParamKeywordNames.lib_package.Δrune;
global using NotInt = go.TypeParamKeywordNames.lib_package.Δnot<nint>;

namespace go.TypeParamKeywordNames;

partial class lib_package {

public partial struct Δnot<T> {
    public T V;
}

internal static T Get⁔<T>(/*this*/ Δnot<T> n) { return n.V.ΔCopy(); }

public partial struct Δclosed<T> {
    public T V;
}

internal static void Set⁔<T>(/*this*/ ref Δclosed<T> c, T v) { assign(ref c.V, v); }

public partial struct Δfrom {
    public nint N;
}

internal static nint Next⁔(/*this*/ Δfrom f) { return f.N + 1; }

public partial struct Δrune {
    public nint N;
}

internal static nint Do⁔(/*this*/ Δrune r) { return r.N; }

public partial struct Δnint<T> {
    public T V;
}
// type Not[T any] = not[T]
// type Closed[T any] = closed[T]
// type Nint[T any] = nint[T]

public static slice<Δfrom> Froms() { return [new(1), new(2)]; }
public static map<@string, Δrune> Runes() { return new map<@string, Δrune>{["a"] = new(3)}; }
public static (Δnot<@string>, ж<Δfrom>) Pair() { return (new Δnot<@string>("n"), Ꮡ(new Δfrom(5))); }

} // end lib_package
