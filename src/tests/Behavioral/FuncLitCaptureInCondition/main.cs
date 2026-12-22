namespace go;

using fmt = fmt_package;

partial class main_package {

internal static bool anyMatch(slice<nint> vals, Func<nint, bool> f) {
    foreach (var (_, v) in range(vals)) {
        if (f(v)) {
            return true;
        }
    }
    return false;
}

internal static void main() {
    var vals = slice<nint>([1, 2, 3]);
    var lookup = new map<nint, bool>{[2] = true, [5] = true};

    var lookupʗ1 = lookup;
    if (anyMatch(vals, [GoFunc("main.func1")] (nint u) => lookupʗ1[u])) {
        fmt.Println("if:", true);
    }

    {
        nint extra = 7;
        var lookupʗ2 = lookup;
        if (anyMatch(vals, [GoFunc("main.func2")] (nint u) => lookupʗ2[u] || u == extra)) {
            fmt.Println("if-init:", true);
        }
    }

    bool againᴛ1 = false;
    for (nint iᴛ1 = 0; ; againᴛ1 = true) {
        var i = iᴛ1;
        if (againᴛ1) {
            i++;
        }
        var lookupʗ3 = lookup;
        if (!(i < 2 && anyMatch(vals, [GoFunc("main.func3")] (nint u) => lookupʗ3[u + i]))) break;
        fmt.Println("for:", i);
        iᴛ1 = i;
    }

    nint n = 0;
    var lookupʗ4 = lookup;
    while (anyMatch(vals, [GoFunc("main.func4")] (nint u) => lookupʗ4[u] && n < 2)) {
        fmt.Println("while:", n);
        n++;
    }
}

} // end main_package
