namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct I8 /*num:int8*/;
partial struct U8 /*num:uint8*/;
partial struct I16 /*num:int16*/;
partial struct I32 /*num:int32*/;
partial struct U32 /*num:uint32*/;
partial struct I64 /*num:int64*/;
partial struct U64 /*num:uint64*/;

internal static UntypedInt bias => 1023;
internal static UntypedInt one => 1;

internal static (U32 r, @string msg) negative(nint n) { U32 r = default; @string msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("negative.func1")] () => {
        var e = recover(); if (e != nil) {
            msg = fmt.Sprint(e);
        }
    }, ref ᒐ);
    r = (U32)(((uint32)1).Lsh((int64)(n)));
    (r, msg) = (r, "no panic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r, msg); }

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

    U32 a = (U32)(((uint32)1).Lsh(s31));
    U32 b = (U32)(((uint32)1).Lsh(s33));
    I64 c = (I64)(((int64)1).Lsh(s63));
    I64 d = (I64)(((int64)1).Lsh(s65));
    fmt.Println("literal:", a, b, c, d);

    U8 e = (U8)(((uint8)1).Lsh(s7));
    U8 f = (U8)(((uint8)1).Lsh(s9));
    U8 g = (U8)(((uint8)1).Lsh(s33));
    I16 h = (I16)(((int16)3).Lsh(s3));
    I16 i = (I16)(((int16)1).Lsh(s40));
    fmt.Println("narrow:", e, f, g, h, i);

    U32 j = (U32)(((uint32)0x80000000U).Rsh(s33));
    I32 k = (I32)(((int32)(-1024)).Rsh(s33));
    I32 l = (I32)(((int32)(-1024)).Rsh(s1));
    fmt.Println("right:", j, k, l);

    U64 m = (U64)(((uint64)one).Lsh(s65));
    U32 n = (U32)(((uint32)(bias + 1)).Lsh(s1));
    U32 o = (U32)(((uint32)(bias + 1)).Lsh(s33));
    I64 p = (I64)(((int64)(bias + 1)).Lsh(s63));
    fmt.Println("constant:", m, n, o, p);

    I32 t = (I32)(((int32)(-bias)).Lsh(s1));
    I32 u = (I32)(((int32)(~bias)).Lsh(s33));
    U32 w = (U32)(((uint32)(+bias)).Lsh(s33));
    I64 x = (I64)(((int64)(-bias)).Rsh(s65));
    U64 y = (U64)(((uint64)(+one)).Lsh(s63));
    fmt.Println("signed:", t, u, w, x, y);

    I8 z8 = (I8)(((int8)1).Lsh(s7));
    I8 z9 = (I8)(((int8)1).Lsh(s9));
    fmt.Println("narrow signed:", z8, z9);

    U32 q = 2;
    fmt.Println("expression:", q + (U32)(((uint32)1).Lsh(s33)), (U32)(q | (U32)(((uint32)1).Lsh(s9))), (U32)(q & ((U32)(((uint32)1).Lsh(s33)))) == 0);

    var (r, msg) = negative(-1);
    fmt.Println("negative:", r, msg);

    computed(s3, s7, s40);
}

internal static (I64, U8) pair(nuint n) { return ((I64)((int64)(6 / 2) << (int)(n & 63)), (U8)((U8)(uint8)(200 % 128 << (int)(n & 7)))); }

internal static void computed(nuint s3, nuint s7, nuint s40) {
    I64 a = (I64)((int64)(6 / 2) << (int)(s40 & 63));
    I64 b = (I64)((int64)(1 + 2) << (int)(s40 & 63));
    I64 c = (I64)((int64)(-7 / 2) << (int)(s40 & 63));
    U32 d = (U32)((uint32)(7 % 4) << (int)(s3 & 31));
    U32 e = (U32)((uint32)(6 - 2) >> (int)(s3 & 1));
    U8 f = (U8)((U8)(uint8)(200 % 128 << (int)(s7 & 7)));
    I16 g = (I16)((I16)(int16)(6 / 2 << (int)(s7 & 15)));
    fmt.Println("computed:", a, b, c, d, e, f, g);

    any held = ((I64)((int64)(5 % 3) << (int)(s40 & 63)));
    any named = ((I64)((int64)(bias + 1) << (int)(s40 & 63)));
    fmt.Printf("held: %T %v %T %v\n"u8, held, held, named, named);

    I64 h = (I64)((int64)(-5) << (int)(s40 & 63));
    I64 i = (I64)(((int64)(one)).Lsh(s40));
    U32 j = (U32)((uint32)(5) << (int)(s7 & 31));
    fmt.Println("in parentheses:", h, i, j);

    var (first, second) = pair(s40);
    var list = slice<U32>([(U32)((uint32)(6 / 2) << (int)(s3 & 31))]);
    list[0] |= (U32)(1 + (U32)((uint32)2 << (int)(s7 & 7)));
    fmt.Println("places:", first, second, list, a == (I64)((int64)(6 / 2) << (int)(s40 & 63)), ((U32)2) + (U32)((uint32)(6 / 2) << (int)(s3 & 3)));
}

} // end main_package
