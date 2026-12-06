namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Path /*@string*/;

partial struct Paths /*[]Path*/;

internal static slice<byte> appendTo(this Path p, slice<byte> buf) {
    return append(buf, p.ꓸꓸꓸ);
}

internal static slice<byte> appendAll<S>(slice<byte> buf, S s)
    where S : /* ~string */ IByteSeq<S, byte>, IAdditionOperators<S, S, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
{
    return append(buf, s.ꓸꓸꓸ);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string genericˢ = "generic"u8;

internal static void main() {
    var buf = slice<byte>("a"u8);
    Path p = (Path)(@string)"bc";
    buf = append(buf, p.ꓸꓸꓸ);
    fmt.Println((@string)buf, len(buf));

    buf = append(buf, ((Path)(@string)""u8).ꓸꓸꓸ);
    fmt.Println((@string)buf, len(buf));

    Path empty = default;
    fmt.Println(len(append(slice<byte>("z"u8), empty.ꓸꓸꓸ)));

    buf = p.appendTo(buf[..1]);
    fmt.Println((@string)buf);

    slice<byte> @out = default;
    foreach (var (_, q) in range<Path>((new Paths(new Path[]{(@string)"x", (@string)"yz", (@string)"é"}.slice())))) {
        @out = append(@out, q.ꓸꓸꓸ);
    }
    fmt.Println((@string)@out, len(@out));

    @out = appendAll(@out[..0], (Path)(@string)genericˢ);
    fmt.Println((@string)@out);

    fmt.Println((@string)append(slice<byte>((@string)p), p.ꓸꓸꓸ));
}

} // end main_package
