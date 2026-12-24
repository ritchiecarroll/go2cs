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

    joined();
}

partial struct counter {
    internal slice<byte> b;
}

internal static @string String(this ref counter c) {
    c.b = append(c.b, (byte)'x');

    return (@string)c.b;
}

internal static nint one(nint n) { return n; }

internal static void joined() { GoFrame ᒐ = default; try {
    var b = slice<byte>(">"u8);

    b = append(b, ("ab"u8 + "cd"u8).slice(0, one(3)));
    b = append(b, ("par"u8).slice(one(1)));
    b = append(b, "twice-sliced"u8.slice(one(1)).slice(0, one(4)));
    b = append(b, ("q\"u8["u8 + ") + ("u8).slice(one(1)));
    b = append(b, ("ab"u8 + ((@string)(new byte[]{0xff}))).slice(one(1)).ꓸꓸꓸ);
    b = append(b, (frac + "-tail").slice(one(6)).ꓸꓸꓸ);
    fmt.Printf("joined: %q\n"u8, b);

    var c = Ꮡ(new counter(b: slice<byte>("cc"u8)));
    var evalᴛ1 = c.String();
    var evalᴛ2 = slice<byte>(evalᴛ1);
    var evalᴛ3 = len(c.b);
    var evalᴛ4 = "quote"u8.slice(0, evalᴛ3);
    var evalᴛ5 = append(evalᴛ2, evalᴛ4);
    var evalᴛ6 = c.String();
    @string held = ((@string)evalᴛ5) + evalᴛ6;
    fmt.Printf("held: %q\n"u8, held);

    defer([GoFunc("joined.func1")] () => {
        fmt.Println("past the end:", recover());
    }, ref ᒐ);
    b = append(b, ("ab"u8 + "cd"u8).slice(0, one(9)));
    fmt.Println("not reached", len(b));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
