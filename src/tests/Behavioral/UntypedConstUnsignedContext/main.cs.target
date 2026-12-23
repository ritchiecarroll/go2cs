namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct varint {
    internal uint64 inVal;
    internal uint64 wantVal;
    internal nint wantCnt;
}

internal static uint64 take(uint64 u) { return u; }

internal static uint32 take32(uint32 u) { return u; }

partial struct mode /*num:uint32*/;

partial struct small /*num:uint8*/;

internal static UntypedInt maskBits => 9;
internal static UntypedInt unit => 1;

internal static uint32 packageMask = (uint32)((1 << (int)(maskBits)) - 1);
internal static uint32 bareMask = (uint32)((1 << (int)(maskBits)) - 1);
internal static mode namedMask = (uint32)((1 << (int)(maskBits)) - 1);
internal static uint8 narrowMask = (uint8)((1 << (int)(maskBits - 5)) - 1);
internal static int8 negative = (int8)(-(1 << (int)(maskBits - 3)) + 1);
internal static nuint nativeMask = (nuint)(3 * ((1 << (int)(maskBits)) - 1) / 2);
internal static uintptr addressMask = (uintptr)((1 << (int)(maskBits)) - 1);
internal static uint32 widest = (uint32)(4294967296L - 1);
internal static uint64 wideMask = (uint64)(2147483648L - unit);
internal static uint32 shifted = (uint32)((((1 << (int)(maskBits)) - 1) << 2));
internal static map<small, uint16> table = new map<small, uint16>{[(uint8)((1 << (int)(maskBits - 6)) - 1)] = (uint16)((1 << (int)(maskBits)) + maskBits)};

internal static (uint32, uint64, mode, small, uint32, uint32, bool) masks(uint32 x, uint64 y, mode z, small b, nuint n) {
    uint32 s = ((uint32)((1 << (int)(maskBits)) - 1)).Lsh(n);

    return (x & (uint32)((1 << (int)(maskBits)) - 1), y & ~(uint64)((1 << (int)(maskBits)) - 1), (mode)(z & (uint32)((1 << (int)(maskBits)) - 1)), (small)(b | (uint8)((1 << (int)(maskBits - 6)) - 1)), s, (uint32)((1 << (int)(maskBits)) - 1) * x, x > (uint32)((1 << (int)(maskBits)) - 1));
}

internal static void constantMasks() {
    uint32 local = (uint32)((1 << (int)(maskBits)) - 1);
    local += (uint32)((1 << (int)(maskBits)) - 1);
    var c = new channel<small>((1 << (int)(maskBits - 6)) - 1);
    c.ᐸꟷ((uint8)((1 << (int)(maskBits - 6)) - 1));
    fmt.Println(packageMask, bareMask, namedMask, narrowMask, negative, nativeMask, addressMask, widest, wideMask, shifted, table);
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7) = masks(0xFFFFFFFFU, (uint64)1 << 40, 0xFFFF, 0x80, 2);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7);
    fmt.Println(take32((uint32)((1 << (int)(maskBits)) - 1)), slice<uint32>([(uint32)((1 << (int)(maskBits)) - 1)]), slice<mode>([(uint32)((1 << (int)(maskBits)) - 1)]), new varint(inVal: (uint64)((1 << (int)(maskBits)) - 1)), local, ᐸꟷ(c), cap(c));
    fmt.Printf("%T %T %v\n"u8, (uint32)((1 << (int)(maskBits)) - 1), (mode)((uint32)((1 << (int)(maskBits)) - 1)), (nint)((1 << (int)(maskBits)) - 1));
}

internal static void main() {
    constantMasks();

    var a = new varint(inVal: 0x7ffffffffUL + 1, wantVal: 0x3ffffffffffUL + 1, wantCnt: 6);
    uint64 d = 0x7ffffffffUL + 1;
    var g = take(0x7ffffffffUL * 2);
    var m = new varint(inVal: 0x7fffffffffffffffUL + 1);
    fmt.Println(a.inVal, a.wantVal, a.wantCnt, d, g, m.inVal);

    uint64 j = 0xffffffffffffffffUL - 1;
    var k = take(0xfffffffffffffff0UL + 1);
    uintptr u = unchecked((nuint)0xfffffffffffffff0UL) + 1;
    fmt.Println(j, k, u);

    var b = new varint(inVal: 0xfffffff + 1);
    int64 e = 34359738368L;
    float64 h = 34359738368D;
    uint64 i = 0x7ffffffffUL;
    fmt.Println(b.inVal, e, h, i);

    uint32 f = unchecked((uint32)(2147483648UL));
    uint32 f2 = unchecked((uint32)(4294901760UL));
    uint64 w = 8589934588UL;
    uintptr p = (nuint)(2147483648UL);
    mode nm = (mode)(2147483648UL);
    var n = take32(unchecked((uint32)(2147483648UL)));
    fmt.Println(f, f2, w, p, nm, n);

    uint32 f3 = (uint32)((2147483648L) - 1);
    uint16 q = (uint16)(2147483648L - 0x7fff0001);
    uint32 sh = ((uint32)1 << 31);
    fmt.Println(f3, q, sh);

    var one = (uint64)1;
    fmt.Println(d == (0x7ffffffffUL + one), j + 2, a.inVal << 28);
}

} // end main_package
