namespace go.GenericInPlaceInterfaceCrossPackage;

partial class slots_package {

partial interface Held_Src<T> /*dyn*/ {
    T Get();
}

partial struct Held<T> {
    public Held_Src<T> Src;
}

partial interface Table_Src<K, V> /*dyn*/ {
    (V, bool) Lookup(K key);
}

partial struct Table<K, V> {
    public Table_Src<K, V> Src;
}

public partial interface Read_s<T> /*dyn*/ {
    T Get();
}

public static partial T Read<T>(Read_s<T> s) { return s.Get(); }

public partial interface Wrap_s<T> /*dyn*/ {
    T Get();
}

public static Held<T> Wrap<T>(Wrap_s<T> s) { return new Held<T>(Src: Wrap_sᴠHeld_Src<T>.ᐧFrom(s)); }

} // end slots_package
