namespace go.GenericUnnamedStructFields;

partial class tablelib_package {

partial struct Table_Rows /*dyn*/ {
    public K Key;
    public V Val;
}

partial struct Table_Last /*dyn*/ {
    public V Val;
}

partial struct Table<K, V> {
    public slice<Table_Rows> Rows;
    public Table_Last Last;
}

internal static void Add⁔<K, V>(/*this*/ ref Table<K, V> t, K k, V v) {
    v = v.ΔCopy();

    t.Rows = append(t.Rows, new Table_Rows<K, V>(k.ΔCopy(), v.ΔCopy()));
    t.Last.Val = v.ΔCopy();
}

} // end tablelib_package
