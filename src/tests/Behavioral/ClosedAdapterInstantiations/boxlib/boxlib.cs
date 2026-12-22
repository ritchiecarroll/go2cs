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

} // end boxlib_package
