namespace go.ForeignNamedPointerFieldIface;

partial class innerlib_package {

partial struct Inner {
    internal nint n;
}

internal static (nint, error) Write⁔(/*this*/ ref Inner i, slice<byte> p) {
    i.n += len(p);
    return (len(p), default);
}

internal static nint N⁔(/*this*/ ref Inner i) { return i.n; }

partial struct Writer {
    internal nint n;
}

internal static (nint, error) Write⁔(/*this*/ ref Writer w, slice<byte> p) {
    w.n += len(p);
    return (len(p), default);
}

internal static nint N⁔(/*this*/ ref Writer w) { return w.n; }

partial interface WI {
    (nint, error) Write(slice<byte> p);
}

} // end innerlib_package
