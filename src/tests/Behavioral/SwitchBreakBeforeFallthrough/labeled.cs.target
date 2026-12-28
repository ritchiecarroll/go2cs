namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (bool skip, bool check) mode(@string name, @string root) {
    bool skip = default;
    bool check = default;

    var matchᴛ1 = false;
    if (name == "disable"u8) { matchᴛ1 = true;
        return (false, false);
    }
    if (name == "allow"u8 || name == "prefer"u8) { matchᴛ1 = true;
        skip = true;
    }
    else if (name == "require"u8) { matchᴛ1 = true;
        do {
            if (root != ""u8) {
                goto nextCase;
            }
            skip = true;
            break;
nextCase:;
            fallthrough = true;
        } while (false);
    }
    if (fallthrough || !matchᴛ1 && name == "verify-ca"u8) { matchᴛ1 = true;
        skip = true;
        check = true;
    }
    else if (name == "verify-full"u8) {
    }
    else if (!matchᴛ1) { /* default: */
        throw panic(name);
    }

    return (skip, check);
}

internal static @string /*s*/ twice(nint n) {
    @string s = default;

    var matchᴛ1 = false;
    if (n is < 2) { matchᴛ1 = true;
        for (nint i = 0; ; i++) {
            if (i == n) {
                goto down;
            }
            s += "-"u8;
        }
down:;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && n is > 90) { matchᴛ1 = true;
        s += "small or big "u8;
    }
    else if (n is 50) { matchᴛ1 = true;
        s += "fifty "u8;
        if (n > 60) {
            goto a;
        }
        goto b;
a:
b:;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1) { /* default: */
        s += "default "u8;
    }

    return s;
}

internal static @string last(nint n) {
    var matchᴛ1 = false;
    var matchᴛ2 = n is 1 || n is 2;
    if (!matchᴛ2) { /* default: */
        goto @out;
@out:;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && n is 1) {
        return "one or none";
    }
    if (n is 2) { matchᴛ1 = true;
        return "two";
    }
    return default;

}

internal static void labeled() {
    foreach (var (_, name) in range(slice<@string>(["disable", "allow", "require", "verify-ca", "verify-full"]))) {
        var (skip, check) = mode(name, "");
        var (skipRoot, checkRoot) = mode(name, "root.crt");
        fmt.Println(name, skip, check, skipRoot, checkRoot);
    }
    foreach (var (_, n) in range(slice<nint>([0, 1, 2, 50, 95]))) {
        fmt.Printf("%d %q %q\n"u8, n, twice(n), last(n));
    }
}

} // end main_package
