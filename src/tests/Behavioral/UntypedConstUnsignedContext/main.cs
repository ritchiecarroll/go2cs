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

internal static void main() {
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

    uint32 f = 0x7fffffff + 1;
    uint32 f2 = 65536 * 65535;
    uint64 w = 0x7fffffff * 4;
    uintptr p = 0x7fffffff + 1;
    mode nm = 0x7fffffff + 1;
    var n = take32(0x7fffffff + 1);
    fmt.Println(f, f2, w, p, nm, n);

    uint32 f3 = (uint32)((2147483648L) - 1);
    uint16 q = (uint16)(2147483648L - 0x7fff0001);
    uint32 sh = ((uint32)1 << 31);
    fmt.Println(f3, q, sh);

    var one = (uint64)1;
    fmt.Println(d == (0x7ffffffffUL + one), j + 2, a.inVal << 28);
}

} // end main_package
