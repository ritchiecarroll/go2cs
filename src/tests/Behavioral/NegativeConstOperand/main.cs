namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct count /*num:nint*/;
partial struct mask /*num:nuint*/;

internal static UntypedInt low => -4;

internal static void main() {
    nint i = 6;
    count n = (count)9;
    mask m = (mask)12;
    nuint u = 5;
    uintptr p = 7;

    fmt.Println((nint)(-2) | i, (nint)(-1) & i, (nint)(-4) ^ i, (nint)(-2) & ~i, i | (nint)(-2), i & ~(nint)(-2));
    fmt.Println(-8 + i, -3 % i, -9 * i, -7 / i, -2 < i, -i | 1);
    fmt.Println((count)(-2 | n), (count)(-1 & n), (count)(-4 ^ n), -8 - n, (count)(n | -2));
    fmt.Println((nint)(+3) | i, (nuint)(+3) & u, (uintptr)(3 | p), (nint)((nint)~0 & i), (nint)(-(2 + 1)) | i, (nint)(-1 << 2) | i, (nint)(-2) | i, (nint)low | i, (count)((nint)low | n));
    fmt.Println((int64)(-2) | (int64)i, (int8)((int8)(-3) | (int8)i), (int32)(-3) & (int32)i);
    fmt.Println((mask)(m & ~(nuint)1), (mask)(~((mask)((mask)0)) & m), (mask)(0xF0 | m));

    nint x = (nint)(-2) | i;
    x |= (nint)(-8);
    x = (nint)(-16) | x & 7;
    fmt.Println(x, (nint)(-1) ^ ((nint)(-1) & i), (nint)(-1) ^ -i);
    var evalᴛ1 = func([GoFunc("main.func1")] nint () => {
        return (nint)(-2) | i;
    })();
    fmt.Println(slice<nint>([(nint)(-2) | i, (nint)(-4) & i])[1], evalᴛ1);

    switch (((nint)(-2) | i)) {
    case var ᴛ when ᴛ == -2: {
        fmt.Println("minus two");
        break;
    }}

    if (((nint)(-1) & i) == 6 && ((nint)(-1) & i) != ((nint)(-2) | i)) {
        fmt.Println("equal");
    }

    any text = ((@string)(rune)(-1));
    fmt.Println(((@string)(nint)low) == "\ufffd"u8, AreEqual(((@string)((nint)(-1))), text));
}

} // end main_package
