namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    g1();
    g2();
    g3();
    g4();
    g5();
    g6();
    g7();
    g8();
    g9();
    g10();
    g11();
}

internal static partial void g1() {
    slice<Func<nint>> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
        fs = append(fs, [GoFunc("g1.func1")] () => i);
    }
    fmt.Println("g1:", fs[0](), fs[1](), fs[2]());
}

internal static partial void g2() {
    slice<Func<nint>> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 6; iᴛ1++) {
        var i = iᴛ1;
        if (i % 2 == 0) {
            iᴛ1 = i;
            continue;
        }
        i++;
        fs = append(fs, [GoFunc("g2.func1")] () => i);
        iᴛ1 = i;
    }
    fmt.Println("g2:", len(fs));
    foreach (var (_, f) in range(fs)) {
        fmt.Println("g2v:", f());
    }
}

internal static void g3() {
    slice<ж<nint>> ps = default;
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = iᴛ1;
        ps = append(ps, Ꮡi);
        iᴛ1 = i;
    }
    fmt.Println("g3:", ps[0].Value, ps[1].Value, ps[2].Value);
}

internal static partial void g4() {
    slice<Action> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = iᴛ1;
        var p = Ꮡi;
        var pʗ1 = p;
        fs = append(fs, [GoFunc("g4.func1")] () => {
            fmt.Println("g4:", pʗ1.Value, Ꮡi.Value);
        });
        iᴛ1 = i;
    }
    foreach (var (_, f) in range(fs)) {
        f();
    }
}

internal static partial void g5() {
    slice<Func<nint>> fs = default;
outer:
    for (nint iᴛ1 = 0; iᴛ1 < 4; iᴛ1++) {
        var i = iᴛ1;
        for (nint j = 0; j < 2; j++) {
            if (i % 2 == 1) {
                i += 10;
                goto continue_outer;
            }
            _ = j;
        }
        fs = append(fs, [GoFunc("g5.func1")] () => i);
continue_outer:;
        iᴛ1 = i;
    }
break_outer:;
    foreach (var (_, f) in range(fs)) {
        fmt.Println("g5:", f());
    }
}

internal static partial void g6() {
    slice<Func<nint>> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 2; iᴛ1++) {
        var i = iᴛ1;
        for (nint iΔ1ᴛ1 = 10; iΔ1ᴛ1 < 12; iΔ1ᴛ1++) {
            var iΔ1 = iΔ1ᴛ1;
            fs = append(fs, [GoFunc("g6.func1")] () => iΔ1);
        }
        fs = append(fs, [GoFunc("g6.func2")] () => i);
    }
    foreach (var (_, f) in range(fs)) {
        fmt.Println("g6:", f());
    }
}

internal static partial void g7() {
    slice<Func<nint>> fs = default;
    for ((nint iᴛ1, nint j) = (0, 100); iᴛ1 < 3; (iᴛ1, j) = (iᴛ1 + 1, j + 2)) {
        var i = iᴛ1;
        _ = j;
        fs = append(fs, [GoFunc("g7.func1")] () => i);
    }
    fmt.Println("g7:", fs[0](), fs[1](), fs[2]());
}

partial struct pt {
    internal nint x, y;
}

internal static partial void g8() {
    slice<Func<nint>> fs = default;
    for (var sᴛ1 = (new pt(x: 1)); sᴛ1.x < 4; sᴛ1.x++) {
        ref var s = ref heap<pt>(out var Ꮡs);
        s = sᴛ1;
        var sʗ1 = s;
        fs = append(fs, [GoFunc("g8.func1")] () => sʗ1.x);
        sᴛ1 = s;
    }
    fmt.Println("g8:", fs[0](), fs[1](), fs[2]());
}

internal static void g9() {
    nint sum = 0;
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
        func([GoFunc("g9.func1")] () => {
            i++;
        })();
        sum += i;
        iᴛ1 = i;
    }
    fmt.Println("g9:", sum);
}

internal static void addTen(ref nint p) { p += 10; }

internal static partial void g10() {
    slice<Func<array<nint>>> fs = default;
    for (var aᴛ1 = array<nint>([0, 5]); aᴛ1[0] < 3; aᴛ1[0]++) {
        var a = aᴛ1.Clone();
        fs = append(fs, [GoFunc("g10.func1")] [return: GoSigDims("func()([2])")] () => a.Clone());
        addTen(ref a[1]);
        aᴛ1 = a.Clone();
    }
    fmt.Println("g10:", fs[0](), fs[1](), fs[2]());
}

partial struct cell {
    internal nint i, n;
}

internal static partial void g11() {
    slice<Func<cell>> fs = default;
    for (var cᴛ1 = (new cell()); cᴛ1.i < 3; cᴛ1.i++) {
        var c = cᴛ1;
        addTen(ref c.n);
        fs = append(fs, [GoFunc("g11.func1")] () => c);
        cᴛ1 = c;
    }
    fmt.Println("g11:", fs[0](), fs[1](), fs[2]());
}

} // end main_package
