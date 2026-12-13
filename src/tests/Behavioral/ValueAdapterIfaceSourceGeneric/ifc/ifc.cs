namespace go.ValueAdapterIfaceSourceGeneric;

partial class ifc_package {

partial interface Getter<T> {
    T Get();
    @string Name();
}

partial interface Plain {
    @string Get();
}

} // end ifc_package
