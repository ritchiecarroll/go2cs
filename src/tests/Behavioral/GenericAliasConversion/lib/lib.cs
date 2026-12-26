namespace go.GenericAliasConversion;

partial class lib_package {

partial struct Box<T> {
    public T V;
    public slice<T> List;
}

internal static T Get⁔<T>(/*this*/ Box<T> b) { return b.V.ΔCopy(); }

public delegate void Seq<T>(Func<T, bool> _);
// type Keyed[K comparable] = map[K]string
// type Boxed[T any] = Box[T]
// type Hook[T any] = func(T) (T, error)

} // end lib_package
