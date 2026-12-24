namespace go;

partial class main_package {

internal partial struct askEarlier_type /*dyn*/ {
    public array<nint> B = new(2);
}

internal static bool askEarlier(any a) {
    var (_, ok) = a._<ж<askEarlier_type>>(ᐧ);
    return ok;
}

} // end main_package
