namespace go;

using flate = compress.flate_package;
using fmt = fmt_package;
using compress;

partial class main_package {

partial struct verb /*@string*/;

partial struct other /*@string*/;

partial struct loud /*@string*/;

internal static @string String(this loud l) { return "loud "u8 + ((@string)l); }

partial struct kind /*num:byte*/;

partial struct wide /*num:rune*/;

internal static readonly verb list = "list"u8;
internal static readonly @string plain = "plain"u8;
internal static readonly @string typed = "typed"u8;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string ownˢ = "own"u8;

internal static @string defined(verb v) {
    switch (ᐧ) {
    case {} when v == "get"u8 || v == "head"u8: {
        return "read";
    }
    case {} when v == ""u8: {
        return "empty";
    }
    case {} when v == @"raw ""text"""u8: {
        return "raw";
    }
    case {} when v == "é\n\x00z"u8: {
        return "escaped";
    }
    case {} when v == (verb)(((@string)(new byte[]{0xff, 0xfe}))): {
        return "bytes";
    }
    case {} when v == ("paren"u8): {
        return "paren";
    }
    case {} when v == list: {
        return "list";
    }
    case {} when v == ((verb)plain): {
        return "plain";
    }
    case {} when v == (verb)("a"u8 + "b"u8): {
        return "sum";
    }
    case {} when v == ((verb)(@string)ownˢ): {
        return "own";
    }}

    return "none";
}

internal static @string /*out*/ through(verb v) {
    @string @out = default;

    var matchᴛ1 = false;
    var matchᴛ2 = v == "one"u8 || (v == "two"u8 || v == "deux"u8) || v == "three"u8;
    if (v == "one"u8) { matchᴛ1 = true;
        @out += "one "u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && (v == "two"u8 || v == "deux"u8)) { matchᴛ1 = true;
        @out += "two "u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ2) { /* default: */
        @out += "rest"u8;
    }
    else if (v == "three"u8) { matchᴛ1 = true;
        @out += "three"u8;
    }

    return @out;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string getˢ = "get"u8;

internal static @string held(any v) {
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, "get"u8) || AreEqual(ᴛ, "head"u8): {
        return "read";
    }
    case var ᴛ when AreEqual(ᴛ, ""u8): {
        return "empty";
    }
    case var ᴛ when AreEqual(ᴛ, @"raw ""text"""u8): {
        return "raw";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)((@string)(new byte[]{0xff, 0xfe}))): {
        return "bytes";
    }
    case var ᴛ when AreEqual(ᴛ, ((verb)(@string)getˢ)): {
        return "a verb";
    }
    case var ᴛ when AreEqual(ᴛ, list): {
        return "list";
    }
    case var ᴛ when AreEqual(ᴛ, plain): {
        return "plain";
    }
    case var ᴛ when AreEqual(ᴛ, typed): {
        return "typed";
    }
    case var ᴛ when AreEqual(ᴛ, (@string)("a"u8 + "b"u8)): {
        return "sum";
    }
    case (nint)1: {
        return "one";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil";
    }}

    return "none";
}

internal static @string /*out*/ heldThrough(any v) {
    @string @out = default;

    var matchᴛ1 = false;
    if (AreEqual(v, "one"u8)) {
        @out += "one "u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && AreEqual(v, "two"u8)) { matchᴛ1 = true;
        @out += "two"u8;
    }

    return @out;
}

internal static @string small(kind k, wide w) {
    @string @out = "";
    switch (k) {
    case var ᴛ when ᴛ == (kind)((rune)'a') || ᴛ == (kind)((rune)'b'): {
        @out += "letter "u8;
        break;
    }
    case var ᴛ when ᴛ == (kind)(7): {
        @out += "seven "u8;
        break;
    }}

    switch (w) {
    case var ᴛ when ᴛ == (wide)((rune)'é'): {
        @out += "accent"u8;
        break;
    }
    case var ᴛ when ᴛ == (wide)(8364): {
        @out += "euro"u8;
        break;
    }}

    return @out;
}

internal static @string generic<T>(T v)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, builtin.StringToType<T>("get"u8)): {
        return "get";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.StringToType<T>(""u8)): {
        return "empty";
    }}

    return "none";
}

internal static @string boxed<T>(T v) {
    v = v.ΔCopy();

    switch (((any)(v).OrTypedNilOf())) {
    case var ᴛ when AreEqual(ᴛ, "get"u8): {
        return "get";
    }
    case (nint)2: {
        return "two";
    }}

    return "none";
}

partial struct Δrecord {
    internal verb verb;
    internal any any;
}

internal static @string fields(ref Δrecord r, map<@string, verb> m) {
    @string @out = "";
    var exprᴛ1 = r.verb;
    switch (ᐧ) {
    case {} when exprᴛ1 == "get"u8: {
        @out += "verb "u8;
        break;
    }}

    switch (r.any) {
    case var ᴛ when AreEqual(ᴛ, "get"u8): {
        @out += "any "u8;
        break;
    }}

    var exprᴛ3 = m["k"];
    switch (ᐧ) {
    case {} when exprᴛ3 == "get"u8: {
        @out += "map "u8;
        break;
    }
    case {} when exprᴛ3 == ""u8: {
        @out += "no key "u8;
        break;
    }}

    main_package.calls++;
    var exprᴛ4 = next();
    switch (ᐧ) {
    case {} when exprᴛ4 == "nothing"u8: {
        break;
    }
    case {} when exprᴛ4 == "get"u8: {
        @out += "call"u8;
        break;
    }}

    return @out;
}

internal static nint calls;

internal static verb next() {
    calls++;
    return getˢ;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string oneˢ = "one"u8;
private static readonly @string twoˢ = "two"u8;
private static readonly @string deuxˢ = "deux"u8;
private static readonly @string threeˢ = "three"u8;
private static readonly @string fourˢ = "four"u8;
private static readonly @string headˢ = "head"u8;
private static readonly object rawTextˢ = (@string)@"raw ""text"""u8;
private static readonly object listˢ = (@string)"list"u8;
private static readonly object plainˢ = (@string)"plain"u8;
private static readonly object typedˢ = (@string)"typed"u8;

internal partial struct main_type /*dyn*/ {
    internal @string s;
}

internal static void main() {
    foreach (var (_, v) in range(slice<verb>([(@string)"get", (@string)"head", ""u8, (@string)@"raw ""text""", (@string)"é\n\x00z", ((@string)(new byte[]{0xff, 0xfe})), (@string)"paren", (@string)"list", (@string)"plain", (@string)"ab", (@string)"own", (@string)"ge", (@string)"gets", (@string)"GET"]))) {
        fmt.Printf("%q %s | "u8, (@string)v, defined(v));
    }
    fmt.Println();
    fmt.Println(through(oneˢ), "|", through(twoˢ), "|", through(deuxˢ), "|", through(threeˢ), "|", through(fourˢ));

    @string text = "namespace get";
    error failing = ((flate.InternalError)(@string)getˢ);
    fmt.Stringer stringer = ((loud)(@string)getˢ);
    error nothing = default;
    ж<verb> pointer = default;
    foreach (var (_, v) in range(slice<any>([getˢ, text[10..], headˢ, (@string)""u8, text[..0], rawTextˢ, ((@string)(new byte[]{0xff, 0xfe})), (verb)(@string)getˢ, (verb)(@string)headˢ, (other)(@string)getˢ, list, listˢ, plainˢ,
        typedˢ, (@string)"ab", (nint)1, (int32)1, (rune)'g', (byte)'g', default, nothing, pointer.OrTypedNil(), slice<byte>("get"u8), array<byte>([(byte)'g', (byte)'e', (byte)'t']), failing, stringer, true, 2.5D, new main_type("get")]))) {
        fmt.Printf("%T %s | "u8, v, held(v));
    }
    fmt.Println();
    fmt.Println(heldThrough("one"), "|", heldThrough("two"), "|", heldThrough((verb)(@string)oneˢ), "|", heldThrough(default), "|");
    fmt.Println(small((rune)'a', (rune)'é'), small(7, (rune)'€'), small(98, (rune)'x'), small(0, 0));
    fmt.Println(generic(getˢ), generic((verb)(@string)getˢ), generic((other)(@string)""u8), generic((verb)(@string)"x"));
    fmt.Println(boxed(getˢ), boxed((verb)(@string)getˢ), boxed<nint>(2), boxed((int64)2), boxed<any>(getˢ));
    var ᴛ1 = new Δrecord((@string)"get", getˢ);

    var ᴛ2 = new Δrecord((@string)"x", (verb)(@string)getˢ);
    fmt.Println(fields(ref ᴛ1, new map<@string, verb>{["k"] = (@string)"get"}), fields(ref ᴛ2, default), calls);
}

} // end main_package
