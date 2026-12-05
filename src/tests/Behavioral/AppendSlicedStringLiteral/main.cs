namespace go;

using fmt = fmt_package;

partial class main_package {

internal static readonly @string frac = ".000000"u8;

internal static readonly @string bytesLit = ((@string)(new byte[]{0xff, 0x00, 0x61, 0x62}));

partial struct Bytes /*[]byte*/;

internal static slice<byte> appendMicrosecs(slice<byte> dst, nint decimals) {
    if (decimals <= 0) {
        return dst;
    }

    return append(dst, ".000000"u8.slice(0, decimals + 1));
}

internal static void main() {
    nint n = 3;
    @string s = "hello";

    slice<byte> dst = default;

    dst = append(dst, ".000000"u8.slice(0, n + 1));
    fmt.Printf("literal low-high: %q\n"u8, dst);

    dst = append(dst[..0], "abcdef"u8[2..4]);
    fmt.Printf("literal const bounds: %q\n"u8, dst);

    dst = append(dst[..0], ("xyz"u8[1..]));
    fmt.Printf("parenthesized: %q\n"u8, dst);

    dst = append(dst[..0], "héllo"u8[1..3]);
    fmt.Printf("multi-byte: %q\n"u8, dst);

    dst = append(dst[..0], ((@string)(new byte[]{0xff, 0x00, 0x61, 0x62}))[1..].ꓸꓸꓸ);
    fmt.Printf("byte escape: %q\n"u8, dst);

    dst = append(dst[..0], s[1..].ꓸꓸꓸ);
    fmt.Printf("variable: %q\n"u8, dst);

    dst = append(dst[..0], frac.slice(0, n).ꓸꓸꓸ);
    fmt.Printf("const name: %q\n"u8, dst);

    dst = append(dst[..0], bytesLit[2..].ꓸꓸꓸ);
    fmt.Printf("const name escape: %q\n"u8, dst);

    for (nint d = 0; d <= 6; d += 3) {
        fmt.Printf("micros %d: %q\n"u8, d, appendMicrosecs(slice<byte>("12:34:56"u8), d));
    }

    Bytes named = default;
    named = append(named, "named"u8[1..4]);
    named = append(named, frac[..2].ꓸꓸꓸ);
    fmt.Printf("named slice: %q %d\n"u8, (slice<byte>)named, len(named));

    var b = new slice<byte>(4);
    nint c = copy(b, "wxyz"u8[1..]);
    fmt.Printf("copy: %d %q\n"u8, c, b);

    @string t = (@string)("qrstuv"u8.slice(n));
    var u = slice<byte>("klmno"u8.slice(0, n));
    fmt.Printf("conversions: %q %q\n"u8, t, u);

    var empty = append(slice<byte>(default), "abc"u8.slice(n));
    fmt.Printf("empty: %d %v\n"u8, len(empty), empty == nil);
}

} // end main_package
