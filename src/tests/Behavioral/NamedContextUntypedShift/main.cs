namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct U8 /*num:uint8*/;
partial struct I16 /*num:int16*/;
partial struct I32 /*num:int32*/;
partial struct U32 /*num:uint32*/;
partial struct I64 /*num:int64*/;
partial struct U64 /*num:uint64*/;

internal static UntypedInt bias => 1023;
internal static UntypedInt one => 1;

internal static (U32 r, @string msg) negative(nint n) {
    U32 r = default;
    @string msg = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("negative.func1")] () => {
            var e = recover(); if (e != nil) {
                msg = fmt.Sprint(e);
            }
        }, ref ᒐ);
        r = (U32)((uint32)1 << (int)(n));
        (r, msg) = (r, "no panic");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return (r, msg);
}

internal static void main() {
    nuint s1 = (nuint)1;
    nuint s3 = (nuint)3;
    nuint s7 = (nuint)7;
    nuint s9 = (nuint)9;
    nuint s31 = (nuint)31;
    nuint s33 = (nuint)33;
    nuint s40 = (nuint)40;
    nuint s63 = (nuint)63;
    nuint s65 = (nuint)65;

    U32 a = (U32)((uint32)1 << (int)(s31));
    U32 b = (U32)((uint32)1 << (int)(s33));
    I64 c = (I64)((int64)1 << (int)(s63));
    I64 d = (I64)((int64)1 << (int)(s65));
    fmt.Println("literal:", a, b, c, d);

    U8 e = (U8)((U8)(uint8)(1 << (int)(s7)));
    U8 f = (U8)((U8)(uint8)(1 << (int)(s9)));
    U8 g = (U8)((U8)(uint8)(1 << (int)(s33)));
    I16 h = (I16)((I16)(int16)(3 << (int)(s3)));
    I16 i = (I16)((I16)(int16)(1 << (int)(s40)));
    fmt.Println("narrow:", e, f, g, h, i);

    U32 j = (U32)((uint32)0x80000000U >> (int)(s33));
    I32 k = (I32)(int32)(-1024 >> (int)(s33));
    I32 l = (I32)(int32)(-1024 >> (int)(s1));
    fmt.Println("right:", j, k, l);

    U64 m = (U64)((uint64)one << (int)(s65));
    U32 n = ((bias + 1) << s1);
    U32 o = ((bias + 1) << s33);
    I64 p = ((bias + 1) << s63);
    fmt.Println("constant:", m, n, o, p);

    U32 q = 2;
    fmt.Println("expression:", q + (U32)((uint32)1 << (int)(s33)), (U32)(q | (U32)((uint32)1 << (int)(s9))), (U32)(q & ((U32)((uint32)1 << (int)(s33)))) == 0);

    var (r, msg) = negative(-1);
    fmt.Println("negative:", r, msg);
}

} // end main_package
