namespace go.GenericEmptyInterface;

partial class lib_package {
// type Value[T any] interface{}

partial struct Holder<T> {
    public any V;
}

public static any Wrap<T>(T v) {
    v = v.ΔCopy();

    return (v).OrTypedNilOf();
}

} // end lib_package
