namespace go;

using fmt = fmt_package;

partial class main_package {

internal static readonly @string digits = "0123456789"u8;

partial struct label /*@string*/;

internal static @string suffix(nint n) {
    var exprᴛ1 = (@string)"fast|slow|off"u8.slice(n);
    switch (ᐧ) {
    case {} when exprᴛ1 == "off"u8: {
        return "off";
    }
    case {} when exprᴛ1 == "slow|off"u8 || exprᴛ1 == "low|off"u8: {
        return "slow";
    }}

    return "other";
}

internal static void main() {
    nint n = 2;
    @string s = "abc";

    var exprᴛ1 = (@string)"abc"u8.slice(0, n);
    switch (ᐧ) {
    case {} when exprᴛ1 == "x"u8: {
        fmt.Println("x");
        break;
    }
    case {} when exprᴛ1 == "ab"u8: {
        fmt.Println("sliced: match");
        break;
    }
    default: {
        fmt.Println("sliced: none");
        break;
    }}

    fmt.Println(suffix(0), suffix(5), suffix(6), suffix(10));

    var exprᴛ2 = (@string)"héllo"u8[1..3];
    var matchᴛ1 = false;
    if (exprᴛ2 == "é"u8) { matchᴛ1 = true;
        fmt.Println("fallthrough: match");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && exprᴛ2 == "l"u8) {
        fmt.Println("fallthrough: next");
    }
    else if (!matchᴛ1) { /* default: */
        fmt.Println("fallthrough: none");
    }

    var exprᴛ3 = (@string)"abc"u8[1..];
    switch (ᐧ) {
    case {} when exprᴛ3 == s[1..]: {
        fmt.Println("variable label: match");
        break;
    }
    default: {
        fmt.Println("variable label: none");
        break;
    }}

    var exprᴛ4 = (@string)"abc"u8.slice(0, n);
    switch (ᐧ) {
    case {} when exprᴛ4 == "xab"u8[1..] || exprᴛ4 == "z"u8: {
        fmt.Println("sliced label: match");
        break;
    }
    default: {
        fmt.Println("sliced label: none");
        break;
    }}

    var exprᴛ5 = (@string)"abc"u8;
    switch (ᐧ) {
    case {} when exprᴛ5 == "abcd"u8.slice(0, n + 1): {
        fmt.Println("whole: match");
        break;
    }
    default: {
        fmt.Println("whole: none");
        break;
    }}

    var exprᴛ6 = (@string)("ab"u8 + "c"u8);
    switch (ᐧ) {
    case {} when exprᴛ6 == "abcd"u8.slice(0, n + 1): {
        fmt.Println("concatenation: match");
        break;
    }
    default: {
        fmt.Println("concatenation: none");
        break;
    }}

    var exprᴛ7 = (@string)"abcdef"u8[1..].slice(0, n);
    switch (ᐧ) {
    case {} when exprᴛ7 == "bc"u8: {
        fmt.Println("slice of a slice: match");
        break;
    }
    default: {
        fmt.Println("slice of a slice: none");
        break;
    }}

    var exprᴛ8 = (@string)("ab"u8 + "cd"u8).slice(n);
    switch (ᐧ) {
    case {} when exprᴛ8 == "cd"u8: {
        fmt.Println("slice of a concatenation: match");
        break;
    }
    default: {
        fmt.Println("slice of a concatenation: none");
        break;
    }}

    var exprᴛ9 = digits.slice(0, n);
    switch (ᐧ) {
    case {} when exprᴛ9 == "01"u8: {
        fmt.Println("constant name: match");
        break;
    }}

    var exprᴛ10 = s.slice(0, n);
    switch (ᐧ) {
    case {} when exprᴛ10 == "abc"u8.slice(0, n): {
        fmt.Println("variable: match");
        break;
    }}

    var exprᴛ11 = ((label)("abc"u8.slice(0, n)));
    switch (ᐧ) {
    case {} when exprᴛ11 == (label)("ab"u8): {
        fmt.Println("defined type: match");
        break;
    }}

    @string t = "abc"u8.slice(n);
    switch (ᐧ) {
    case {} when t == "c"u8: {
        fmt.Println("declared: match");
        break;
    }}

    var exprᴛ13 = "a" + ((@string)"bc"u8.slice(0, n));
    switch (ᐧ) {
    case {} when exprᴛ13 == "abc"u8: {
        fmt.Println("sliced operand: match");
        break;
    }}

    switch (builtin.LiteralByteAt("abc"u8, n)) {
    case (byte)'c': {
        fmt.Println("byte: match");
        break;
    }}

}

} // end main_package
