namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct varint {
    internal uint64 inVal;
    internal uint64 wantVal;
    internal nint wantCnt;
}

internal static uint64 take(uint64 u) { return u; }

internal static void main() {
    var a = new varint(inVal: unchecked((nint)0x7ffffffffL) + 1, wantVal: unchecked((nint)0x3ffffffffffL) + 1, wantCnt: 6);
    uint64 d = unchecked((nint)0x7ffffffffL) + 1;
    var g = take(unchecked((nint)0x7ffffffffL) * 2);
    var m = new varint(inVal: unchecked((nint)0x7fffffffffffffffL) + 1);
    fmt.Println(a.inVal, a.wantVal, a.wantCnt, d, g, m.inVal);

    uint64 j = unchecked((nuint)0xffffffffffffffffUL) - 1;
    var k = take(unchecked((nuint)0xfffffffffffffff0UL) + 1);
    uintptr u = unchecked((nuint)0xfffffffffffffff0UL) + 1;
    fmt.Println(j, k, u);

    var b = new varint(inVal: 0xfffffff + 1);
    int64 e = 34359738368L;
    float64 h = 34359738368D;
    uint64 i = 0x7ffffffffUL;
    fmt.Println(b.inVal, e, h, i);

    var one = (uint64)1;
    fmt.Println(d == (0x7ffffffffUL + one), j + 2, a.inVal << 28);
}

} // end main_package
