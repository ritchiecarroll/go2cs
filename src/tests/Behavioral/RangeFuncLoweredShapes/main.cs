namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using slices = slices_package;

partial class main_package {

partial struct box {
    internal nint n;
    internal slice<nint> seen;
}

internal static iter.Seq<nint> count(nint n) {
    return [GoFunc("count.func1")] (Func<nint, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i)) {
                return;
            }
        }
    };
}

internal static Action<Func<nint, @string, bool>> pairs(nint n) {
    return [GoFunc("pairs.func1")] (Func<nint, @string, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i, fmt.Sprint(i))) {
                return;
            }
        }
    };
}

internal static nint sum(nint n) {
    nint total = 0;
    foreach (var v in range<nint>(count(n).Invoke)) {
        if (v == 3) {
            continue;
        }
        if (v == 7) {
            break;
        }
        total += v;
    }
    return total;
}

internal static (nint idx, @string name, bool ok) find(nint n, nint want) {
    foreach (var (i, s) in range(pairs(n))) {
        if (i == want) {
            return (i, s, true);
        }
    }
    return (-1, "", false);
}

internal static (nint, @string) find2(nint n, nint want) {
    foreach (var (i, s) in range(pairs(n))) {
        if (i == want) {
            return (i, s);
        }
    }
    return (-1, "");
}

internal static void fill(this ref box b, nint n) {
    foreach (var v in range<nint>(count(n).Invoke)) {
        b.n++;
        b.seen = append(b.seen, v);
    }
}

internal static (nint, bool) nested(nint n) {
    nint total = 0;
    foreach (var i in range<nint>(count(n).Invoke)) {
        foreach (var j in range<nint>(count(n).Invoke)) {
            if (j > i) {
                break;
            }
            if (i + j == 5) {
                return (total, true);
            }
            total += j;
        }
        for (nint k = 0; k < 3; k++) {
            if (k == 1) {
                continue;
            }
            if (k == 2) {
                break;
            }
            total++;
        }
        switch (i) {
        case 1: {
            continue;
            break;
        }
        case 2: {
            break;
            break;
        }}

    }
    return (total, false);
}

internal static (nint, @string) assignForm(nint n) {
    nint i = default;
    @string s = default;
    foreach (var (i, s) in range(pairs(n))) {
    }
    return (i, s);
}

internal static nint keyOnly(nint n) {
    nint c = 0;
    foreach ((_, _) in range(pairs(n))) {
        c++;
    }
    foreach (var (i, _) in range(pairs(n))) {
        c += i;
    }
    foreach (var (_, s) in range(pairs(n))) {
        c += len(s);
    }
    return c;
}

internal static nint byName(nint n) {
    var seq = count(n);
    nint c = 0;
    foreach (var v in range<nint>(seq.Invoke)) {
        c += v;
    }
    return c;
}

internal static slice<Func<nint>> closures(nint n) {
    slice<Func<nint>> fs = default;
    foreach (var v in range<nint>(count(n).Invoke)) {
        fs = append(fs, [GoFunc("closures.func1")] () => v * v);
    }
    return fs;
}

internal static nint shadow(nint n) {
    nint v = 100;
    foreach (var vΔ1 in range<nint>(count(n).Invoke)) {
        _ = vΔ1;
    }
    foreach (var vΔ2 in range<nint>(count(n).Invoke)) {
        _ = vΔ2;
    }
    return v;
}

internal static slice<@string> withMaps() {
    var m = new map<@string, nint>{["a"] = 1, ["b"] = 2, ["c"] = 3};
    var keys = slices.Sorted(maps.Keys<map<@string, nint>, @string, nint>(m));
    slice<@string> @out = default;
    foreach (var (i, k) in range<nint, @string>(slices.All<slice<@string>, @string>(keys).Invoke)) {
        @out = append(@out, fmt.Sprint(i, k, m[k]));
    }
    return @out;
}

internal static void main() {
    fmt.Println(sum(10));
    var (ᴛ1, ᴛ2, ᴛ3) = find(5, 3);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = find(5, 9);
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = find2(5, 4);
    fmt.Println(ᴛ7, ᴛ8);
    var b = Ꮡ(new box());
    b.fill(3);
    b.fill(3);
    fmt.Println(b.n, b.seen);
    var (ᴛ9, ᴛ10) = nested(4);
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = nested(9);
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14) = assignForm(4);
    fmt.Println(ᴛ13, ᴛ14);
    fmt.Println(keyOnly(4));
    fmt.Println(byName(5));
    foreach (var (_, f) in range(closures(4))) {
        fmt.Print(f(), " ");
    }
    fmt.Println();
    fmt.Println(shadow(3));
    fmt.Println(withMaps());
}

} // end main_package
