namespace go.ValueAdapterClosedGeneric;

partial class ifc_package {

partial interface Getter<T> {
    T Now();
}

partial interface Source {
    @string Name();
}

} // end ifc_package
