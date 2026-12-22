namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct wide /*num:int64*/;

partial struct uwide /*num:uint64*/;

partial struct text /*@string*/;

partial struct letter /*num:byte*/;

internal const uint64 k = /* 'k' */ 107;

internal static nuint next() { return 'n'; }

internal static void main() {
    var i8 = (int8)'a';
    var i16 = (int16)'b';
    var i32 = (int32)'c';
    var i64 = (int64)'d';
    nint i = (nint)'e';
    fmt.Println((@string)i8, (@string)i16, (@string)i32, (@string)i64, (@string)i);
    var u8 = (uint8)'f';
    var u16 = (uint16)'g';
    var u32 = (uint32)'h';
    var u64 = (uint64)'i';
    nuint u = (nuint)'j';
    var p = (uintptr)(rune)'m';
    fmt.Println((@string)u8, (@string)u16, (@string)u32, (@string)(int64)u64, (@string)(int64)u, (@string)(int64)p, (@string)(int64)k, (@string)(int64)next());
    fmt.Println((@string)((int64)(u64 + 1)), (@string)((int64)(u * 1 + 2)), (@string)(int64)((wide)65), (@string)(int64)(uint64)((uwide)66), (@string)(byte)((letter)200), (text)(@string)(int64)u64, (text)((@string)(int64)(uint64)(((uwide)67) + 1)), (text)(@string)i64);

    i64 += 4294967296L;
    i += unchecked((nint)(1099511627776L));
    u32 += ((uint32)1 << 31);
    u64 += ((uint64)1 << 63);
    u += ((nuint)1 << 32);
    fmt.Printf("%q %q %q %q %q\n"u8, (@string)i64, (@string)i, (@string)u32, (@string)(int64)u64, (@string)(int64)u);
    fmt.Printf("%q %q %q %q\n"u8, (@string)(int64)((wide)i64), (@string)(int64)(uint64)((uwide)u64), (text)(@string)(int64)u64, (text)(@string)i64);
    fmt.Printf("%q %q %q %q\n"u8, (@string)(rune)(-1), (@string)(int64)(-1), (@string)(rune)0xD800, (@string)((rune)0x10FFFF + 1));
    fmt.Println(((@string)i64) == "\uFFFD"u8, "x" + ((@string)(int64)u64) + "y", len((@string)(int64)(uint64)0x20AC), slice<byte>((@string)(int64)(nuint)233));

    @string s = "";
    foreach (var (_, r) in range(slice<uint64>([0x48, 0xE9, 0x4E16, 0x1F600]))) {
        s += ((@string)(int64)r);
    }
    fmt.Println(s, len(s));
}

} // end main_package
