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
    fmt.Println(fromLabel<@string>(namedˢ), (@string)fromLabel<slice<byte>>(namedˢ), fromRaw<@string>((Raw)slice<byte>((@string)"raw"u8)), (@string)fromRaw<slice<byte>>((Raw)slice<byte>((@string)"raw"u8)));

    var rawSrc = slice<byte>("raw-b"u8);
    var rawSame = fromBytes<Raw>(rawSrc);
    rawSame[0] = (byte)'R';
    fmt.Println((@string)(slice<byte>)fromString<Raw>("raw-s"), (@string)(slice<byte>)rawSame, (@string)rawSrc, (@string)(slice<byte>)constant<Raw>(), (@string)(slice<byte>)fromLabel<Raw>((@string)"lr"));
}

} // end main_package
