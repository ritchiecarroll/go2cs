namespace go.PredeclaredNameShadows;

partial class genlib_package {

partial struct List<T> /*[]T*/;

partial struct Dict<K, V> /*map[K, V]*/;

partial struct Grid<T> /*[]array<T>*/;

partial struct Base {
    public nint N;
}

partial struct AnyBuckets<T> /*[]map<any, T>*/;

partial struct Buckets<T> /*[]map<nint, T>*/;

partial struct Counts<T> /*[]map<nint, nint>*/;

} // end genlib_package
