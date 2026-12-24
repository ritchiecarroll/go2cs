namespace go;

using fmt = fmt_package;

partial class main_package {

internal static @string classify(nint n) {
    @string @out = default;
    var matchᴛ1 = false;
    if (n is 1) { matchᴛ1 = true;
        @out = "one";
    }
    else if (n is 2) { matchᴛ1 = true;
        @out = "two";
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && n is 3) {
        @out += "-three"u8;
    }
    else if (!matchᴛ1) { /* default: */
        @out += "-other"u8;
    }

    return @out;
}

internal static void first(nint x) {
    var matchᴛ1 = false;
    if (x is < 2) { matchᴛ1 = true;
        fmt.Print("small ");
    }
    else if (x is < 4) { matchᴛ1 = true;
        fmt.Print("falls ");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && x is < 6) {
        fmt.Print("middle ");
    }
    else if (!matchᴛ1 && x is < 8) { matchᴛ1 = true;
        fmt.Print("large ");
    }

    fmt.Println(x);
}

internal static @string firstOrDefault(nint x) {
    var matchᴛ1 = false;
    if (x is < 2) { matchᴛ1 = true;
        return "small";
    }
    if (x is < 4) { matchᴛ1 = true;
        fmt.Print("falls ");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && (x is < 6 or 9)) { matchᴛ1 = true;
        fmt.Print("middle ");
    }
    else if (!matchᴛ1 && x is < 8) {
        return "large";
    }
    else if (!matchᴛ1) { /* default: */
        return "none";
    }

    return "after";
}

internal static bool ask(@string name, bool answer) {
    fmt.Print(name, "? ");
    return answer;
}

internal static void asked(nint x) {
    var matchᴛ2 = (ask("zero", x == 0)) ? 1 : (ask("big", x > 5)) ? 3 : (ask("odd", x % 2 == 1)) ? 4 : 0;
    if (matchᴛ2 == 1) {
        fmt.Print("zero ");
    }
    else if (matchᴛ2 == 0) { /* default: */
        fmt.Print("default ");
        fallthrough = true;
    }
    if (fallthrough || matchᴛ2 == 3) {
        fmt.Print("big ");
    }
    else if (matchᴛ2 == 4) {
        fmt.Print("odd ");
    }

    fmt.Println(x);
}

internal static nint number(nint x) {
    fmt.Print("n", x, " ");
    return x;
}

internal static void labels(nint x) {
    nint y = x;
    var yᴛ1 = y;
    var matchᴛ2 = (yᴛ1 == number(0) || yᴛ1 == number(1)) ? 1 : (yᴛ1 == number(2)) ? 2 : (yᴛ1 == number(3)) ? 4 : (yᴛ1 == number(4)) ? 5 : 0;
    if (matchᴛ2 == 1) {
        fmt.Print("low ");
    }
    else if (matchᴛ2 == 2) {
        fmt.Print("two ");
        fallthrough = true;
    }
    if (fallthrough || matchᴛ2 == 0) { /* default: */
        fmt.Print("default ");
    }
    else if (matchᴛ2 == 4) {
        fmt.Print("three ");
        fallthrough = true;
    }
    if (fallthrough || matchᴛ2 == 5) {
        fmt.Print("four ");
    }

    fmt.Println(x);
}

internal static void values(any x) {
    var matchᴛ1 = false;
    if (x == nil) { matchᴛ1 = true;
        fmt.Print("nil ");
    }
    else if (x is (nint)1) { matchᴛ1 = true;
        fmt.Print("one ");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && x is (nint)2) {
        fmt.Print("two ");
    }
    else if (!matchᴛ1 && x is not (nint)3) { matchᴛ1 = true;
        fmt.Print("not three ");
    }

    fmt.Println(x);
}

internal static void leaves(nint x) {
    var matchᴛ1 = false;
    if (x is > 5) { matchᴛ1 = true;
        do {
            fmt.Print("above five ");
            if (x == 7) {
                break;
            }
            fallthrough = true;
        } while (false);
    }
    if (fallthrough || !matchᴛ1 && x is > 4) { matchᴛ1 = true;
        fmt.Print("above four ");
    }

    var matchᴛ2 = false;
    if (x % 2 is 1) { matchᴛ2 = true;
        do {
            fmt.Print("odd ");
            if (x % 3 == 0) {
                break;
            }
            fallthrough = true;
        } while (false);
    }
    if (fallthrough || !matchᴛ2 && x is < 8) {
        fmt.Print("below eight ");
    }
    else if (!matchᴛ2 && ((x < 8) || (ask("below ten", x < 10)))) { matchᴛ2 = true;
        fmt.Print("below ten ");
    }

    fmt.Println(x);
}

internal static void main() {
    foreach (var x in range(10)) {
        leaves(x);
        first(x);
        fmt.Println(firstOrDefault(x), x);
        asked(x);
        labels(x);
    }
    foreach (var (_, x) in range(slice<any>([default, (nint)1, (nint)2, (nint)3, (@string)"s"]))) {
        values(x);
    }
    fmt.Println(classify(1));
    fmt.Println(classify(2));
    fmt.Println(classify(3));
    fmt.Println(classify(9));
}

} // end main_package
