namespace go.AdapterStructSideCollision.proto;

partial class bytes_package {

partial struct Reader {
    public nint Left;
}

internal static (nint, error) Read⁔(/*this*/ ref Reader r, slice<byte> p) {
    nint n = min(len(p), r.Left);

    foreach (var i in range(n)) {
        p[i] = (byte)'z';
    }

    r.Left -= n;

    return (n, default);
}

} // end bytes_package
