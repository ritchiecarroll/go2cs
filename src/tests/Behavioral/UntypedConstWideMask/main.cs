namespace go;

using fmt = fmt_package;

partial class main_package {

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst maskᶜ = GoBigConst.Parse("10633823862292363665388054147449749504");

internal static bool isHost(byte c) {
    GoBigConst mask = /* 0 |
	(1<<26-1)<<'A' |
	(1<<26-1)<<'a' |
	(1<<10-1)<<'0' |
	1<<'_' |
	1<<'@' |
	1<<'-' |
	1<<'.' |
	1<<'[' |
	1<<']' |
	1<<':' */
            maskᶜ;

    return ((uint64)((((uint64)1).Lsh((uint64)(c))) & (/* mask & (1<<64 - 1) */ 576284830442979328UL)) | (uint64)((((uint64)1).Lsh((uint64)((byte)(c - 64)))) & (/* mask >> 64 */ 576460746666278911UL))) != 0;
}

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst maskᶜ1 = GoBigConst.Parse("170141183460469231731687303711589138944");

internal static bool validHeaderValueByte(byte c) {
    GoBigConst mask = /* 0 |
	(1<<(0x7f-0x21)-1)<<0x21 |
	1<<0x20 |
	1<<0x09 */
            maskᶜ1;

    return ((uint64)((((uint64)1).Lsh((uint64)(c))) & ~(/* mask & (1<<64 - 1) */ 18446744069414584832UL)) | (uint64)((((uint64)1).Lsh((uint64)((byte)(c - 64)))) & ~(/* mask >> 64 */ 9223372036854775807UL))) == 0;
}

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst maskᶜ2 = GoBigConst.Parse("1180591620717411303432");

internal static uint64 smallHigh(byte c) {
    GoBigConst mask = /* 1<<70 | 1<<3 */
            maskᶜ2;

    return (uint64)((((uint64)1).Lsh((uint64)(c))) & (/* mask & (1<<64 - 1) */ 8UL)) | (uint64)((((uint64)1).Lsh((uint64)((byte)(c - 64)))) & (/* mask >> 64 */ 64UL));
}

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst maskᶜ3 = GoBigConst.Parse("85070591730234615902737140005361156224");

internal static uintptr nativeWidth(byte c) {
    GoBigConst mask = /* 1<<126 | 1<<65 | 1<<7 */
            maskᶜ3;

    return (uintptr)((uintptr)((((uintptr)1).Lsh((uint64)(c))) & (uintptr)((nuint)(/* mask & (1<<64 - 1) */ 128UL))) | (uintptr)((((uintptr)1).Lsh((uint64)((byte)(c - 64)))) & (uintptr)(unchecked((nuint)(/* mask >> 64 */ 4611686018427387906UL)))));
}

internal static void main() {
    nint hosts = 0;
    nint values = 0;
    for (nint i = 0; i < 256; i++) {
        var c = (byte)i;
        if (isHost(c)) {
            hosts++;
        }
        if (validHeaderValueByte(c)) {
            values++;
        }
    }
    fmt.Println("isHost count:", hosts);
    fmt.Println("validHeaderValueByte count:", values);

    fmt.Println("isHost samples:", isHost((byte)'a'), isHost((byte)'Z'), isHost((byte)'9'), isHost((byte)':'), isHost((byte)' '), isHost(200));
    fmt.Println("value samples:", validHeaderValueByte((byte)'a'), validHeaderValueByte(0x09), validHeaderValueByte(0x00), validHeaderValueByte(0x80));

    foreach (var (_, c) in range(slice<byte>([3, 6, 70, 8, 64]))) {
        fmt.Printf("smallHigh(%d) = %d\n"u8, c, smallHigh(c));
    }
    foreach (var (_, c) in range(slice<byte>([7, 65, 126, 8, 64]))) {
        fmt.Printf("nativeWidth(%d) = %d\n"u8, c, nativeWidth(c));
    }
}

} // end main_package
