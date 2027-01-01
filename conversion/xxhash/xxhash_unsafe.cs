namespace go.github.com.cespare.xxhash.v2;

using @unsafe = unsafe_package;

partial class xxhash_package {

public static uint64 Sum64String(@string s) {
    var b = ~Ꮡ(new sliceHeader(s, len(s))).Reinterpret<sliceHeader, slice<byte>>();
    return Sum64(b);
}

internal static (nint n, error err) WriteString⁔(/*this*/ ж<Digest> Ꮡd, @string s) {
    Ꮡd.Write(~Ꮡ(new sliceHeader(s, len(s))).Reinterpret<sliceHeader, slice<byte>>());
    return (len(s), default);
}

partial struct sliceHeader {
    internal @string s;
    internal nint cap;
}

} // end xxhash_package
