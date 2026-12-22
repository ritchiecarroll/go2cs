namespace go.ClosedAdapterInstantiations;

partial class boxlib_package {

partial interface Keyed {
    @string Key();
}

partial struct Entry<K, V> {
    public K ΔK;
    public V ΔV;
}

internal static K Key⁔<K, V>(/*this*/ Entry<K, V> e) { return e.ΔK.ΔCopy(); }

partial interface Conv<T, R> {
    R Do(T _);
}

partial struct Fixed<T> {
    public nint N;
}

internal static nint Do⁔<T>(/*this*/ ref Fixed<T> f, T _) {
    f.N++;
    return f.N;
}

partial interface Named {
    @string Name();
}

partial struct Inner {
    public @string S;
}

internal static @string Name⁔(/*this*/ Inner i) { return i.S; }

partial struct Wrap<T> {
    /*embed*/ public Inner Inner;
    public T V;
}

partial interface Tagged<T> {
    @string Tag();
}

partial struct Same<A, B> {
    public @string S;
}

internal static @string Tag⁔<A, B>(/*this*/ Same<A, B> s) { return s.S; }

partial interface Getter<T> {
    T Get();
    nint Size();
}

partial struct Ints {
    public slice<nint> V;
}

internal static slice<nint> Get⁔(/*this*/ Ints i) { return i.V; }
internal static nint Size⁔(/*this*/ Ints i) { return len(i.V); }

partial struct Strings {
    public slice<@string> V;
}

internal static slice<@string> Get⁔(/*this*/ ref Strings s) { return s.V; }
internal static nint Size⁔(/*this*/ ref Strings s) { return len(s.V); }

partial struct Plain {
    public @string S;
}

internal static @string Tag⁔(/*this*/ Plain p) { return p.S; }

partial struct Counted {
    public nint N;
}

internal static @string Tag⁔(/*this*/ ref Counted c) {
    c.N++;
    return (@string)(rune)('0' + c.N);
}

} // end boxlib_package
