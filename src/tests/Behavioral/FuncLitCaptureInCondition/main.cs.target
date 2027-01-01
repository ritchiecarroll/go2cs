namespace go;

using fmt = fmt_package;

partial class main_package {

internal static partial bool anyMatch(slice<nint> vals, Func<nint, bool> f) {
    foreach (var (_, v) in range(vals)) {
        if (f(v)) {
            return true;
        }
    }
    return false;
}

partial struct walk {
    internal array<nint> left = new(3);
    internal nint sp;
    internal item entry;
}

partial struct item {
    internal nint n;
}

internal static ж<item> last;

internal static void fill(nint n, ж<item> Ꮡto) {
    ref var to = ref Ꮡto.DerefOrNull();

    to.n = n;
    last = Ꮡto;
}

internal static bool next(this ж<walk> Ꮡw) {
    ref var w = ref Ꮡw.DerefOrNull();

    if (w.sp == 0) {
        return false;
    }

    w.sp--;
    fill(w.left[w.sp], Ꮡw.Ꮡentry);

    return true;
}

internal static walk start() { return new walk(left: array<nint>([3, 2, 1]), sp: 3); }

internal static slice<ж<nint>> steps;

internal static void step(ж<nint> Ꮡi) {
    ref var i = ref Ꮡi.DerefOrNull();

    i++;
    steps = append(steps, Ꮡi);
}

internal static partial void main() {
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

    for (var wᴛ1 = start(); ; ) {
        ref var w = ref heap<walk>(out var Ꮡw);
        w = wᴛ1.ΔClone();
        if (!(Ꮡw.next())) break;
        if (w.entry.n == 2) {
            wᴛ1 = w.ΔClone();
            continue;
        }

        fmt.Println("address:", w.entry.n, w.sp, last == Ꮡw.Ꮡentry);
        wᴛ1 = w.ΔClone();
    }

    slice<Func<nint>> kept = default;

    for (var wᴛ2 = start(); ; ) {
        ref var w = ref heap<walk>(out var Ꮡw);
        w = wᴛ2.ΔClone();
        if (!(Ꮡw.next())) break;
        var wʗ1 = w;
        kept = append(kept, [GoFunc("main.func5")] () => wʗ1.entry.n);
        wᴛ2 = w.ΔClone();
    }

    foreach (var (_, f) in range(kept)) {
        fmt.Print(f(), " ");
    }

    fmt.Println();

    bool againᴛ2 = false;
    for (nint iᴛ2 = 0; ; againᴛ2 = true) {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = iᴛ2;
        if (againᴛ2) {
            step(Ꮡi);
        }
        if (!(i < 3)) break;
        fmt.Print(i, " ");
        iᴛ2 = i;
    }

    foreach (var (_, p) in range(steps)) {
        fmt.Print(p.Value, " ");
    }

    fmt.Println();
}

} // end main_package
