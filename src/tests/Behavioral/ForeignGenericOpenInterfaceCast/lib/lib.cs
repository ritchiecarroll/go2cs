namespace go.ForeignGenericOpenInterfaceCast;

partial class lib_package {

partial interface Getter<T> {
    T Get();
}

partial struct Box<T> {
    public T V;
}

internal static T Get⁔<T>(/*this*/ Box<T> b) { return b.V.ΔCopy(); }

partial interface Valuer<V> {
    V Value();
}

partial struct Pair<K, V> {
    public K Key;
    public V Val;
}

internal static V Value⁔<K, V>(/*this*/ Pair<K, V> p) { return p.Val.ΔCopy(); }

} // end lib_package
