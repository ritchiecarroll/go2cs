namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct MyInt /*num:nint*/;

partial struct MyString /*@string*/;

public static UntypedInt K => 2;
public static readonly @string S = "ess"u8;
public static UntypedFloat F => 0.5;
public static UntypedInt R => /* 'r' */ 114;
public const int64 T = 7;
public static MyInt M => 4;
public static readonly MyString N = "n"u8;

internal static any get(any v) { return v; }

internal static @string kinds(any x) {
    switch (x) {
    case (nint)1: {
        return "int";
    }
    case 2.5D: {
        return "float";
    }
    case (rune)'a': {
        return "rune";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("a"u8)): {
        return "string";
    }
    case var ᴛ when AreEqual(ᴛ, 1D + 2D.i()): {
        return "complex";
    }
    case var ᴛ when AreEqual(ᴛ, true): {
        return "bool";
    }}

    return fmt.Sprintf("none(%T)"u8, x);
}

internal static @string named(any x) {
    switch (x) {
    case var ᴛ when AreEqual(ᴛ, (nint)(K)): {
        return "K";
    }
    case var ᴛ when AreEqual(ᴛ, S): {
        return "S";
    }
    case var ᴛ when AreEqual(ᴛ, (float64)(F)): {
        return "F";
    }
    case var ᴛ when AreEqual(ᴛ, (int32)(R)): {
        return "R";
    }
    case T: {
        return "T";
    }
    case var ᴛ when AreEqual(ᴛ, M): {
        return "M";
    }
    case var ᴛ when AreEqual(ᴛ, N): {
        return "N";
    }
    case var ᴛ when AreEqual(ᴛ, ((MyInt)9)): {
        return "MyInt(9)";
    }}

    return fmt.Sprintf("none(%T)"u8, x);
}

internal static @string exprs(any x) {
    switch (x) {
    case var ᴛ when AreEqual(ᴛ, (nint)(1 + 1)): {
        return "1+1";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)(1 << 3)): {
        return "1<<3";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)(-1)): {
        return "-1";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)(2 * K)): {
        return "2*K";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("a"u8 + "b"u8)): {
        return "a+b";
    }
    case var ᴛ when AreEqual(ᴛ, S + "!"): {
        return "S+!";
    }
    case var ᴛ when AreEqual(ᴛ, (rune)'a' + 1): {
        return "'a'+1";
    }
    case var ᴛ when AreEqual(ᴛ, 1.0D / 4D): {
        return "1.0/4";
    }}

    return fmt.Sprintf("none(%T)"u8, x);
}

internal static @string multi(any x) {
    switch (x) {
    case (nint)10 or (nint)11 or (nint)12: {
        return "10-12";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)20) || AreEqual(ᴛ, (@string)("twenty"u8)) || AreEqual(ᴛ, 20.5D) || AreEqual(ᴛ, false): {
        return "mixed";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("x"u8)) || AreEqual(ᴛ, (@string)("y"u8)): {
        return "x|y";
    }}

    return fmt.Sprintf("none(%T)"u8, x);
}

internal static @string defaultFirst(any x) {
    switch (x) {
    default: {
        return "default";
    }
    case (nint)1: {
        return "one";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("a"u8)): {
        return "a";
    }}

}

internal static @string defaultMiddle(any x) {
    switch (x) {
    case (nint)1: {
        return "one";
    }
    default: {
        return "default";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("a"u8)): {
        return "a";
    }}

}

internal static @string defaultLast(any x) {
    switch (x) {
    case (nint)1: {
        return "one";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("a"u8)): {
        return "a";
    }
    default: {
        return "default";
    }}

}

internal static @string fall(any x) {
    @string @out = "";
    var matchᴛ1 = false;
    if (x is (nint)1) { matchᴛ1 = true;
        @out += "one,"u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && AreEqual(x, (@string)("a"u8))) { matchᴛ1 = true;
        @out += "a,"u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && x is 2.5D) { matchᴛ1 = true;
        @out += "2.5,"u8;
    }
    else if (x is (nint)3) {
        @out += "three,"u8;
    }
    else if (!matchᴛ1) { /* default: */
        @out += "default,"u8;
    }

    return @out;
}

internal static @string call(any x) {
    switch (get(x)) {
    case (nint)1: {
        return "one";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("a"u8)): {
        return "a";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)(1 + 1)): {
        return "two";
    }}

    return "none";
}

internal static @string typed(any x) {
    switch (x) {
    case var ᴛ when AreEqual(ᴛ, (int8)1): {
        return "int8";
    }
    case var ᴛ when AreEqual(ᴛ, (int16)1): {
        return "int16";
    }
    case var ᴛ when AreEqual(ᴛ, (int32)1): {
        return "int32";
    }
    case var ᴛ when AreEqual(ᴛ, (int64)1): {
        return "int64";
    }
    case var ᴛ when AreEqual(ᴛ, (nuint)1): {
        return "uint";
    }
    case var ᴛ when AreEqual(ᴛ, (uint8)1): {
        return "uint8";
    }
    case var ᴛ when AreEqual(ᴛ, (uint16)1): {
        return "uint16";
    }
    case var ᴛ when AreEqual(ᴛ, (uint32)1): {
        return "uint32";
    }
    case var ᴛ when AreEqual(ᴛ, (uint64)1): {
        return "uint64";
    }
    case var ᴛ when AreEqual(ᴛ, (uintptr)1): {
        return "uintptr";
    }
    case var ᴛ when AreEqual(ᴛ, (float32)1F): {
        return "float32";
    }
    case var ᴛ when AreEqual(ᴛ, (float64)1D): {
        return "float64";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)1): {
        return "int";
    }
    case var ᴛ when AreEqual(ᴛ, ((MyString)(@string)"a")): {
        return "MyString";
    }
    case var ᴛ when AreEqual(ᴛ, ((@string)"a"u8)): {
        return "string";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil";
    }}

    return fmt.Sprintf("none(%T)"u8, x);
}

internal static @string tagless(any y) {
    switch (ᐧ) {
    case {} when y is (nint)2: {
        return "y==2";
    }
    case {} when AreEqual(y, (nint)(-1)): {
        return "y==-1";
    }
    case {} when AreEqual(y, (@string)("s")): {
        return "y==s";
    }
    case {} when AreEqual(y, (nint)(K)): {
        return "y==K";
    }
    case {} when !AreEqual(y, (nint)0) && AreEqual(y, 2.5D): {
        return "y==2.5";
    }
    case {} when AreEqual((nint)3, y): {
        return "3==y";
    }}

    return fmt.Sprintf("none(%T)"u8, y);
}

internal static @string ifs(any y) {
    if (AreEqual(y, (nint)2)) {
        return "y==2";
    }
    if (AreEqual(y, (@string)("s"))) {
        return "y==s";
    }
    if (!AreEqual(y, (nint)0)) {
        return "y!=0";
    }
    return "y==0";
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string essˢ = "ess"u8;
private static readonly object essˢ2 = (@string)"ess!"u8;
private static readonly object twentyˢ = (@string)"twenty"u8;

internal static void main() {
    var widths = slice<any>([(nint)1, (int8)1, (int16)1, (int32)1, (int64)1, (nuint)1, (uint8)1, (uint16)1, (uint32)1, (uint64)1,
        (uintptr)1, (float32)1F, (float64)1D, (MyInt)1]);

    fmt.Println("kinds");
    foreach (var (_, x) in range(append(widths, (any)2.5D, (any)((float32)2.5F), (any)((rune)'a'), (any)((byte)'a'), (any)((@string)"a"), (any)((MyString)(@string)"a"), (any)(1D + 2D.i()), (any)((complex64)(1F + 2F.i())), (any)(true), (any)(default)))) {
        fmt.Printf("  %T %v -> %s\n"u8, x, x, kinds(x));
    }

    fmt.Println("named");
    foreach (var (_, x) in range(slice<any>([(nint)2, (int64)2, essˢ, (MyString)(@string)essˢ, 0.5D, (float32)0.5F, (rune)'r', (int64)7, (nint)7, (MyInt)4, (nint)4,
        (MyString)(@string)"n", (@string)"n", (MyInt)9, (nint)9]))) {
        fmt.Printf("  %T %v -> %s\n"u8, x, x, named(x));
    }

    fmt.Println("exprs");
    foreach (var (_, x) in range(slice<any>([(nint)2, (nint)8, (nint)(-1), (nint)4, (@string)"ab", essˢ2, (rune)'b', (nint)98, 0.25D, (int64)2, (uint8)8]))) {
        fmt.Printf("  %T %v -> %s\n"u8, x, x, exprs(x));
    }

    fmt.Println("multi");
    foreach (var (_, x) in range(slice<any>([(nint)10, (nint)12, (int16)11, (nint)20, twentyˢ, 20.5D, false, (@string)"y", (MyString)(@string)"x", (nint)13]))) {
        fmt.Printf("  %T %v -> %s\n"u8, x, x, multi(x));
    }

    fmt.Println("default");
    foreach (var (_, x) in range(slice<any>([(nint)1, (@string)"a", (int64)1, (MyString)(@string)"a", default]))) {
        fmt.Printf("  %T %v -> %s %s %s\n"u8, x, x, defaultFirst(x), defaultMiddle(x), defaultLast(x));
    }

    fmt.Println("fall");
    foreach (var (_, x) in range(slice<any>([(nint)1, (@string)"a", 2.5D, (nint)3, (int64)1, (@string)"b"]))) {
        fmt.Printf("  %T %v -> %s\n"u8, x, x, fall(x));
    }

    fmt.Println("call");
    foreach (var (_, x) in range(slice<any>([(nint)1, (@string)"a", (nint)2, (int32)1, (MyString)(@string)"a"]))) {
        fmt.Printf("  %T %v -> %s\n"u8, x, x, call(x));
    }

    fmt.Println("typed");
    foreach (var (_, x) in range(append(widths, (any)((@string)"a"), (any)((MyString)(@string)"a"), (any)(default)))) {
        fmt.Printf("  %T %v -> %s\n"u8, x, x, typed(x));
    }

    fmt.Println("strings");
    fmt.Println(" ", ((@string)"a"u8) < "b"u8, ((@string)"b"u8) >= "a"u8, ((@string)"ab"u8) > "b"u8, ((@string)"b"u8) <= "ab"u8, ((@string)""u8) < "a"u8);
    fmt.Println(" ", S < "f", S + "x" > "ess", ((@string)("a"u8 + "b"u8)) < "ac"u8, N < "o"u8);
    fmt.Println(" ", ((@string)"a"u8) == "a"u8, ((@string)"a"u8) != "a"u8, ((@string)"ab"u8) == "a"u8 + "b"u8, S == "ess", ((@string)"é"u8) > "z"u8);
    fmt.Println(" ", ((@string)"ab"u8[..1]) == "a", ((@string)"ab"u8[..1]) != "a", ((@string)"ab"u8[1..]) < "c", ((@string)"abc"u8[..2]) >= "ab");

    fmt.Println("tagless");
    foreach (var (_, y) in range(slice<any>([(nint)2, (int32)2, (nint)(-1), (@string)"s", (MyString)(@string)"s", 2.5D, (float32)2.5F, (nint)3, (int8)3, (nint)0, default]))) {
        fmt.Printf("  %T %v -> %s %s\n"u8, y, y, tagless(y), ifs(y));
    }

    fmt.Println("separators");
    @string ls = "\u2028";
    @string ps = "\u2029";
    fmt.Println(" ", len(ls), len(ps), ls == "\u2028"u8, ps == "\u2029"u8, slice<byte>("a\u2028b\u2029c"u8));
    @string nel = "x\u0085y";
    var lr = (rune)'\u2028';
    @string raw = @"p q r";
    fmt.Println(" ", len(nel), nel == "x\u0085y"u8, lr == '\u2028', len(raw), raw == "p\u2028q\u2029r"u8);

    fmt.Println("pick");
    foreach (var (_, v) in range(slice<any>([(nint)1, (nint)2, (nint)(-1), (nint)1024, (nint)16, (nint)3, 0.25D, (int32)1, (int64)3, (uint8)16, (float32)0.25F, (@string)"x"]))) {
        fmt.Printf("  %T %v -> %s\n"u8, v, v, pick(v));
    }

    fmt.Println("wide");
    foreach (var (_, v) in range(slice<any>([unchecked((nint)(2147483648L)), (int64)(2147483648L), (uint32)((uint32)1 << 31), unchecked((nint)(1099511627777L)), (int64)(1099511627777L), unchecked((nint)(-8589934592L)), (nint)1]))) {
        fmt.Printf("  %T %v -> %s\n"u8, v, v, wide(v));
    }

    fmt.Println("plain");
    foreach (var (_, n) in range(slice<nint>([0x7fffffff, unchecked((nint)0x80000000L), -unchecked((nint)0x80000000L), -unchecked((nint)0x80000001L), unchecked((nint)(1099511627776L)), 7]))) {
        fmt.Println(" ", n, plain(n));
    }
    foreach (var (_, u) in range(slice<nuint>([0xffffffffU, unchecked((nuint)0x100000000UL), 1, (nuint)1 << 33, 2]))) {
        fmt.Println(" ", u, unsigned(u));
    }

    foreach (var (_, n) in range(slice<nint>([0x7fffffff, unchecked((nint)0x80000000L), unchecked((nint)0x100000001L), 3]))) {
        fmt.Println(" ", n, edge(n));
    }
    foreach (var (_, u) in range(slice<nuint>([0xffffffffU, unchecked((nuint)0x100000000UL), 3]))) {
        fmt.Println(" ", u, edgeU(u));
    }

    interfaceLabels();
}

internal static UntypedInt big => 3;
internal static UntypedFloat quarter => .25;

internal static @string pick(any v) {
    switch (v) {
    case (nint)1 or (nint)2: {
        return "small";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)(-1)): {
        return "minus one";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)(1 << 10)): {
        return "kilo";
    }
    case (nint)0x10: {
        return "sixteen";
    }
    case var ᴛ when AreEqual(ᴛ, (nint)(big)): {
        return "big";
    }
    case var ᴛ when AreEqual(ᴛ, (float64)(quarter)): {
        return "quarter";
    }}

    return "other";
}

public static UntypedInt Big => /* 1 << 40 */ 1099511627776;

internal static @string wide(any v) {
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, unchecked((nint)0x80000000L)): {
        return "2^31";
    }
    case var ᴛ when AreEqual(ᴛ, unchecked((nint)(1099511627777L))): {
        return "Big+1";
    }
    case var ᴛ when AreEqual(ᴛ, unchecked((nint)(-8589934592L))): {
        return "-2^33";
    }}

    return "other";
}

internal static nint bigInt => /* 1 << 40 */ unchecked((nint)1099511627776);

internal static @string plain(nint n) {
    switch (n) {
    case 0x7fffffff: {
        return "max32";
    }
    case var ᴛ when ᴛ == unchecked((nint)0x80000000L): {
        return "over";
    }
    case var ᴛ when ᴛ == -unchecked((nint)0x80000000L): {
        return "min32";
    }
    case var ᴛ when ᴛ == -unchecked((nint)0x80000001L): {
        return "under";
    }
    case var ᴛ when ᴛ == bigInt: {
        return "big";
    }}

    return "none";
}

internal static @string unsigned(nuint u) {
    switch (u) {
    case 0xffffffffU: {
        return "max32";
    }
    case var ᴛ when ᴛ == unchecked((nuint)0x100000000UL): {
        return "over";
    }
    case var ᴛ when ᴛ == 1 || ᴛ == ((nuint)1 << 33): {
        return "list";
    }}

    return "none";
}

internal static @string edge(nint n) {
    switch (n) {
    case 0x7fffffff: {
        return "max32";
    }
    case var ᴛ when ᴛ == unchecked((nint)0x80000000L): {
        return "over";
    }
    case var ᴛ when ᴛ == unchecked((nint)0x100000001L): {
        return "over32";
    }}

    return "none";
}

internal static @string edgeU(nuint u) {
    switch (u) {
    case 0xffffffffU: {
        return "max32";
    }
    case var ᴛ when ᴛ == unchecked((nuint)0x100000000UL): {
        return "over";
    }}

    return "none";
}

partial interface number {
    nint sign();
}

partial struct real /*num:float64*/;

internal static nint sign(this real f) { return trunc<nint>(f); }

partial struct count /*num:nint*/;

internal static nint sign(this count c) { return (nint)c; }

partial struct pair {
    internal nint a, b;
}

internal static nint sign(this ref pair p) { return p.a; }

internal static number zero = ((real)0D);
internal static number three = ((count)3);
internal static ж<pair> shared = Ꮡ(new pair(1, 2));
internal static number first = new pairжnumber(shared);
internal static number none = new pairжnumber(((ж<pair>)nil));
internal static number empty;
internal static any word = (@string)"three";
internal static any width = (int64)3;

internal static number label(@string name) {
    fmt.Print(name, " ");

    if (name == "zero"u8) {
        return zero;
    }

    return three;
}

internal static @string realTag(real f) {
    switch (f) {
    case var ᴛ when AreEqual(ᴛ, three): {
        return "three";
    }
    case var ᴛ when AreEqual(ᴛ, zero): {
        return "zero";
    }
    default: {
        return "other";
    }}

}

internal static @string countTag(count c) {
    switch (c) {
    case var ᴛ when AreEqual(ᴛ, zero) || AreEqual(ᴛ, empty): {
        return "zero or empty";
    }
    case var ᴛ when ᴛ == (count)(7) || AreEqual(ᴛ, three): {
        return "seven or three";
    }}

    return "other";
}

internal static @string pointerTag(ж<pair> p) {
    switch (p) {
    case var ᴛ when AreEqual(ᴛ, first): {
        return "first";
    }
    case var ᴛ when AreEqual(ᴛ, none): {
        return "none";
    }
    case var ᴛ when AreEqual(ᴛ, empty): {
        return "empty";
    }}

    return "other";
}

internal static @string /*out*/ otherTags(@string s, nint i, int64 w) {
    @string @out = default;

    switch (ᐧ) {
    case {} when AreEqual(s, width): {
        @out += "width "u8;
        break;
    }
    case {} when AreEqual(s, word): {
        @out += "word "u8;
        break;
    }
    default: {
        @out += "other "u8;
        break;
    }}

    switch (i) {
    case var ᴛ when AreEqual(ᴛ, width): {
        @out += "width "u8;
        break;
    }
    default: {
        @out += "other "u8;
        break;
    }}

    var matchᴛ1 = false;
    if (AreEqual(w, word)) { matchᴛ1 = true;
        @out += "word"u8;
    }
    else if (AreEqual(w, width)) {
        @out += "width"u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && w is 4) { matchᴛ1 = true;
        @out += " four"u8;
    }

    return @out;
}

internal static void interfaceLabels() {
    fmt.Println(realTag(0D), realTag(3D), realTag(1D));
    fmt.Println(countTag(0), countTag(3), countTag(7), countTag(1));
    fmt.Println(pointerTag(shared), pointerTag(nil), pointerTag(Ꮡ(new pair(1, 2))));
    fmt.Println(otherTags("three", 3, 3));
    fmt.Println(otherTags("four", 4, 4));

    switch (((count)3)) {
    case var ᴛ when AreEqual(ᴛ, label("zero")): {
        fmt.Println("zero");
        break;
    }
    case var ᴛ when AreEqual(ᴛ, label("three")): {
        fmt.Println("three");
        break;
    }
    case var ᴛ when AreEqual(ᴛ, label("never")): {
        fmt.Println("never");
        break;
    }}

}

} // end main_package
