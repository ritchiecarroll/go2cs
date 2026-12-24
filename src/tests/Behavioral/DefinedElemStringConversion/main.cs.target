namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct namedString /*@string*/;

partial struct namedByte /*num:byte*/;
partial struct namedRune /*num:rune*/;

partial struct namedByteSlice /*[]namedByte*/;
partial struct namedRuneSlice /*[]namedRune*/;

partial struct plainByteSlice /*[]byte*/;

partial struct plainRuneSlice /*[]rune*/;

internal static nint takesBytes(slice<byte> b) { return len(b); }

internal static nint takesNamedBytes(slice<namedByte> b) { return len(b); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string hLloˢ = "héllo"u8;

internal static void main() {
    ref var ns = ref heap(new namedString(), out var Ꮡns);
    ns = (@string)"hi";
    fmt.Println(slice<byte>((@string)ns));
    fmt.Println(slice<rune>((@string)ns));
    fmt.Println(takesBytes(slice<byte>((@string)ns)));

    var pns = Ꮡns;
    fmt.Println(slice<byte>((@string)pns.Value));

    namedString wide = hLloˢ;
    fmt.Println(len(slice<byte>((@string)wide)), len(slice<rune>((@string)wide)));

    var nb = builtin.widen<byte, namedByte>(slice<byte>((@string)"hello"u8), elemᴛ0 => (namedByte)elemᴛ0);
    fmt.Println(nb, len(nb));

    var nr = builtin.widen<rune, namedRune>(slice<rune>((@string)"héllo"u8), elemᴛ0 => (namedRune)elemᴛ0);
    fmt.Println(nr, len(nr));

    @string plain = "abc";
    fmt.Println(builtin.widen<byte, namedByte>(slice<byte>(plain), elemᴛ0 => (namedByte)elemᴛ0));

    var nbs = ((namedByteSlice)builtin.widen<byte, namedByte>(slice<byte>((@string)"abc"u8), elemᴛ0 => (namedByte)elemᴛ0));
    var nrs = ((namedRuneSlice)builtin.widen<rune, namedRune>(slice<rune>((@string)"héllo"u8), elemᴛ0 => (namedRune)elemᴛ0));
    fmt.Println(nbs, nrs);

    @string plainVar = "abc";
    fmt.Println(((namedByteSlice)builtin.widen<byte, namedByte>(slice<byte>(plainVar), elemᴛ0 => (namedByte)elemᴛ0)), (plainByteSlice)slice<byte>(plainVar));

    fmt.Println(((namedByteSlice)builtin.widen<byte, namedByte>(slice<byte>((@string)ns), elemᴛ0 => (namedByte)elemᴛ0)), (plainByteSlice)slice<byte>((@string)ns));

    fmt.Println(takesNamedBytes(builtin.widen<byte, namedByte>(slice<byte>((@string)"wxyz"u8), elemᴛ0 => (namedByte)elemᴛ0)));

    fmt.Println(builtin.widen<byte, namedByte>(slice<byte>((@string)ns), elemᴛ0 => (namedByte)elemᴛ0));

    fmt.Println(((@string)builtin.widen<namedByte, byte>(slice<namedByte>([104, 105]), elemᴛ0 => (byte)elemᴛ0)));
    fmt.Println(((@string)builtin.widen<namedByte, byte>((slice<namedByte>)nbs, elemᴛ0 => (byte)elemᴛ0)));
    fmt.Println(((@string)builtin.widen<namedRune, rune>(slice<namedRune>([104, 233, 105]), elemᴛ0 => (rune)elemᴛ0)));
    fmt.Println(((@string)builtin.widen<namedRune, rune>((slice<namedRune>)nrs, elemᴛ0 => (rune)elemᴛ0)));

    @string src = "abc";
    var copyOf = builtin.widen<byte, namedByte>(slice<byte>(src), elemᴛ0 => (namedByte)elemᴛ0);
    copyOf[0] = 122;
    fmt.Println(src, ((@string)builtin.widen<namedByte, byte>(copyOf, elemᴛ0 => (byte)elemᴛ0)));

    fmt.Println(slice<byte>("lit"u8));
    fmt.Println(slice<byte>(plain));
    fmt.Println(slice<rune>(plain));
    var pbs = (plainByteSlice)slice<byte>((@string)"abc"u8);
    fmt.Println(pbs, (@string)(slice<byte>)pbs);

    fmt.Println((plainByteSlice)slice<byte>((@string)("a"u8 + "b"u8)), ((namedByteSlice)builtin.widen<byte, namedByte>(slice<byte>((@string)("c"u8 + "d"u8)), elemᴛ0 => (namedByte)elemᴛ0)), builtin.widen<byte, namedByte>(slice<byte>((@string)("e"u8 + "f"u8)), elemᴛ0 => (namedByte)elemᴛ0));
    fmt.Println((@string)(slice<rune>)((plainRuneSlice)slice<rune>((@string)("h"u8 + "é"u8 + "l"u8))), len((plainRuneSlice)slice<rune>((@string)("h"u8 + "é"u8))));
    fmt.Println((plainRuneSlice)slice<rune>((@string)("p"u8)), (plainByteSlice)slice<byte>((@string)("q"u8 + "r"u8)), ((namedRuneSlice)builtin.widen<rune, namedRune>(slice<rune>((@string)("s"u8)), elemᴛ0 => (namedRune)elemᴛ0)));
}

} // end main_package
