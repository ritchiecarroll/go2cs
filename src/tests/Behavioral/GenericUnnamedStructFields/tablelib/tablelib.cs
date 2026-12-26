namespace go.GenericUnnamedStructFields;

partial class tablelib_package {

partial struct Table_Rows<K, V> /*dyn*/ {
    public K Key;
    public V Val;
}

partial struct Table_Last<V> /*dyn*/ {
    public V Val;
}

partial struct Table<K, V> {
    public slice<Table_Rows<K, V>> Rows;
    public Table_Last<V> Last;
}

internal static void Add⁔<K, V>(/*this*/ ref Table<K, V> t, K k, V v) {
    v = v.ΔCopy();

    t.Rows = append(t.Rows, new Table_Rows<K, V>(k.ΔCopy(), v.ΔCopy()));
    global::go.golib.GoValueAssign.CopyInto(ref t.Last.Val, v);
}

} // end tablelib_package
