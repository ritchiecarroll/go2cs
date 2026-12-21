namespace go.DefinedOverGenericContainer;

partial class lib_package {

partial struct List<T> /*[]T*/;

internal static T First⁔<T>(/*this*/ List<T> l) { return l[0].ΔCopy(); }

partial struct Dict<K, V> /*map[K, V]*/;

partial struct Arr<T> /*[3]T*/;

partial struct Entry {
    public nint N;
}

partial struct IList /*List<nint>*/;

partial struct IDict /*Dict<@string, nint>*/;

} // end lib_package
