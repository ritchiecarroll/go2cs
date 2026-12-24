namespace go;

partial class main_package {

internal partial struct askEarlier_type<T> /*dyn*/ {
    public slice<T> Items;
}

internal static nint askEarlier<T>(any a) {
    var (p, ok) = a._<ж<askEarlier_type<T>>>(ᐧ); if (ok) {
        p.Value.Items = (~p).Items[1..];
        return len((~p).Items);
    }
    return -1;
}

} // end main_package
