namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (T, T) split<T>(T b)
    where T : /* string | []byte */ IByteSeq<T, byte>, new()
{
    switch (((any)b).type()) {
    case @string bΔ1: {
        return (builtin.ByteSeqToType<T>(bΔ1[..1]), builtin.ByteSeqToType<T>(bΔ1[1..]));
    }
    case slice<byte> bΔ1: {
        return (builtin.ByteSeqToType<T>(bΔ1[..1]), builtin.ByteSeqToType<T>(bΔ1[1..]));
    }}
    throw panic("unreachable");
}

partial interface Text<ΔT> {
    //  Type constraints: ~string | ~[]byte
    // Derived operators: none
}

partial struct Label /*@string*/;

partial struct Raw /*[]byte*/;

internal static T fromString<T>(@string s)
    where T : /* Text */ IByteSeq<T, byte>, new()
{ return builtin.ByteSeqToType<T>(s); }

internal static T fromBytes<T>(slice<byte> b)
    where T : /* Text */ IByteSeq<T, byte>, new()
{ return builtin.ByteSeqToType<T>(b); }

internal static T constant<T>()
    where T : /* Text */ IByteSeq<T, byte>, new()
{ return builtin.ByteSeqToType<T>((@string)("const"u8)); }

internal static T fromLabel<T>(Label l)
    where T : /* Text */ IByteSeq<T, byte>, new()
{ return builtin.ByteSeqToType<T>((@string)(l)); }

internal static T fromRaw<T>(Raw r)
    where T : /* string | []byte */ IByteSeq<T, byte>, new()
{ return builtin.ByteSeqToType<T>((slice<byte>)(r)); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string xyzˢ = "xyz"u8;
private static readonly @string namedˢ = "named"u8;

internal static void main() {
    var (h, r) = split(xyzˢ);
    fmt.Println(h, r);

    var (hb, rb) = split(slice<byte>("uvw"u8));
    fmt.Println((@string)hb, (@string)rb);

    var src = slice<byte>("abc"u8);
    var same = fromBytes<slice<byte>>(src);
    same[0] = (byte)'z';
    fmt.Println((@string)src, (@string)same);

    @string s = "def";
    var cp = fromString<slice<byte>>(s);
    cp[0] = (byte)'q';
    fmt.Println(s, (@string)cp);

    var b = slice<byte>("ghi"u8);
    @string str = fromBytes<@string>(b);
    b[0] = (byte)'G';
    fmt.Println(str, (@string)b);

    fmt.Println(fromString<Label>("label"), fromBytes<Label>(slice<byte>("bytes"u8)), constant<@string>(), (@string)constant<slice<byte>>());
    var evalᴛ1 = fromLabel<@string>(namedˢ);
    var evalᴛ2 = fromLabel<slice<byte>>(namedˢ);
    var evalᴛ3 = ((Raw)slice<byte>((@string)"raw"u8));
    var evalᴛ4 = fromRaw<@string>(evalᴛ3);
    var evalᴛ5 = ((Raw)slice<byte>((@string)"raw"u8));
    var evalᴛ6 = fromRaw<slice<byte>>(evalᴛ5);
    fmt.Println(evalᴛ1, (@string)evalᴛ2, evalᴛ4, (@string)evalᴛ6);

    var rawSrc = slice<byte>("raw-b"u8);
    var rawSame = fromBytes<Raw>(rawSrc);
    rawSame[0] = (byte)'R';
    var evalᴛ7 = fromString<Raw>("raw-s");
    var evalᴛ8 = constant<Raw>();
    var evalᴛ9 = fromLabel<Raw>((@string)"lr");
    fmt.Println((@string)(slice<byte>)evalᴛ7, (@string)(slice<byte>)rawSame, (@string)rawSrc, (@string)(slice<byte>)evalᴛ8, (@string)(slice<byte>)evalᴛ9);
}

} // end main_package
