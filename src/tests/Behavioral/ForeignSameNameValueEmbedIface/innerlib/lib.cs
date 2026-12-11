namespace go.ForeignSameNameValueEmbedIface;

partial class innerlib_package {

partial struct Inner {
    internal nint n;
}

internal static (nint, error) Write⁔(/*this*/ ref Inner i, slice<byte> p) {
    i.n += len(p);
    return (len(p), default);
}

internal static nint N⁔(/*this*/ ref Inner i) { return i.n; }

} // end innerlib_package
