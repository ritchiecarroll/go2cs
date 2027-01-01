namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint scan(slice<nint> vals) {
    nint best = -1;
    foreach (var (_, v) in range(vals)) {
        if (v < 0) {
            goto keep;
        }
        if (v > best) {
            best = v;
        }
keep:;
    }
    return best;
}

internal static @string gotoEndOfFunc(nint v) {
    @string msg = "small";
    if (v > 10) {
        goto big;
    }
    return msg;
big:
    msg = "big";
    return msg;
}

internal static nint nestedGotoEnd(slice<slice<nint>> rows) {
    nint total = 0;
    foreach (var (_, row) in range(rows)) {
        foreach (var (_, v) in range(row)) {
            if (v == 0) {
                goto skip;
            }
            total += v;
skip:;
        }
    }
    return total;
}

internal static partial @string labeledDeclaration(nint n) {
    if (n > 9) {
        var errΔ1 = fmt.Errorf("block %d"u8, n);
        return errΔ1.Error();
    }

    foreach (var i in range(n)) {
        var errΔ2 = fmt.Errorf("loop %d"u8, i); if (i == 2) {
            fmt.Println(errΔ2);
            goto skip;
        }
    }

skip:
    var err = fmt.Errorf("end %d"u8, n);
    return err.Error();
}

internal static void main() {
    fmt.Println(labeledDeclaration(1), labeledDeclaration(5), labeledDeclaration(10));
    fmt.Println(scan([3, -1, 7, 2, -5, 5]));
    fmt.Println(gotoEndOfFunc(3), gotoEndOfFunc(20));
    fmt.Println(nestedGotoEnd([[1, 2, 3], [4, 0, 6], [7, 8]]));
}

} // end main_package
