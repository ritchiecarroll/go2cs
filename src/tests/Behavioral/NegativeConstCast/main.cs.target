namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint maxInt => /* int(^uint(0) >> 1) */ unchecked((nint)9223372036854775807);

internal static nint minInt => /* -maxInt - 1 */ unchecked((nint)(-9223372036854775808));

internal const int64 minInt64 = /* int64(-1 << 63) */ -9223372036854775808;

internal const int32 minInt32 = /* int32(-1 << 31) */ -2147483648;

internal static UntypedInt negSmall => -7;

partial struct Big /*num:int64*/;

internal static Big minBig => /* -1 << 63 */ -9223372036854775808;

partial struct Native /*num:nint*/;

internal static Native minNative => /* Native(-maxInt - 1) */ unchecked((Native)(-9223372036854775808));

internal static Native negNative => -3;

internal static Native bigNative => /* 1 << 40 */ unchecked((Native)1099511627776);

internal static UntypedFloat negF => -1.5e300;

internal static nint use(nint n) { return n; }

internal static Big useBig(Big b) { return b; }

internal static void main() {
    nint localMin = /* -maxInt - 1 */ unchecked((nint)(-9223372036854775808));

    fmt.Println(minInt, minInt64, minInt32, (nint)(negSmall), minBig, minNative, negNative, bigNative, (float64)(negF), localMin);
    fmt.Println(use(minInt), use(unchecked((nint)(-9223372036854775808L))), (int64)minInt, useBig(minBig), useBig((Big)(-9223372036854775808L)), (Native)(unchecked((nint)(-9223372036854775808L))));
}

} // end main_package
