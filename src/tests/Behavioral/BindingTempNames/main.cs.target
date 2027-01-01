namespace go;

using fmt = fmt_package;

partial class main_package {

internal static slice<Func<nint>> /*fs*/ inside(slice<any> xs, slice<nint> ns) {
    slice<Func<nint>> fs = default;

    foreach (var (_, x) in range(xs)) {
        switch (x.type()) {
        case float64 vᴛ1: {
            ref var v = ref heap(vᴛ1, out var Ꮡv);
            var p = Ꮡv;
            p.Value++;
            foreach (var (_, vᴛ2) in range(ns)) {
                var vΔ1 = vᴛ2;

                vΔ1++;
                fs = append(fs, [GoFunc("inside.func1")] () => vΔ1);
            }
            fmt.Println(v);
            break;
        }
        case nint v: {
            foreach (var (_, vᴛ3) in range(ns)) {
                var vΔ2 = vᴛ3;

                vΔ2++;
                fs = append(fs, [GoFunc("inside.func2")] () => vΔ2);
            }
            fs = append(fs, [GoFunc("inside.func3")] () => {
                v++;
                return v;
            });
            break;
        }
        case @string v: {
            fs = append(fs, [GoFunc("inside.func4")] () => {
                v += "x"u8;
                return len(v);
            });
            foreach (var iᴛ1 in range(len(ns))) {
                var vΔ3 = iᴛ1;
                vΔ3++;
                fs = append(fs, [GoFunc("inside.func5")] () => {
                    vΔ3++;
                    return vΔ3;
                });
            }
            break;
        }
        case array<nint> vᴛ2 when vᴛ2.Length == 2: {
            ref var v = ref heap(vᴛ2.Clone(), out var Ꮡv);
            foreach (var (_, vᴛ4) in range(v.ΔRangeSnapshot())) {
                var vΔ4 = vᴛ4;

                vΔ4++;
                fs = append(fs, [GoFunc("inside.func6")] () => {
                    vΔ4++;
                    return vΔ4;
                });
            }
            var p = Ꮡv;
            fmt.Println(p.Value);
            break;
        }
        case slice<nint> vᴛ3: {
            ref var v = ref heap(vᴛ3, out var Ꮡv);
            foreach (var iᴛ2 in range(len(v))) {
                var vΔ5 = iᴛ2;
                vΔ5++;
                fs = append(fs, [GoFunc("inside.func7")] () => {
                    vΔ5++;
                    return vΔ5;
                });
            }
            var p = Ꮡv;
            foreach (var i in range(len(p.ValueSlot))) {
                foreach (var iᴛ3 in range(1)) {
                    var vΔ6 = iᴛ3;
                    vΔ6 += i;
                    fs = append(fs, [GoFunc("inside.func8")] () => vΔ6);
                }
            }
            fmt.Println(len(p.ValueSlot));
            break;
        }}
    }
    return fs;
}

internal static slice<Func<nint>> /*fs*/ around(slice<any> xs) {
    slice<Func<nint>> fs = default;

    foreach (var (_, vᴛ1) in range(xs)) {
        var v = vᴛ1;

        if (v == nil) {
            v = 9.5D;
        }
        switch (v.type()) {
        case float64 vΔ1ᴛ1: {
            ref var vΔ1 = ref heap(vΔ1ᴛ1, out var ᏑvΔ1);
            var p = ᏑvΔ1;
            p.Value++;
            fs = append(fs, [GoFunc("around.func1")] () => trunc<nint>(ᏑvΔ1.Value));
            break;
        }}
    }
    foreach (var (iᴛ1, rᴛ1) in (@string)"ab") {
        var i = iᴛ1;
        var r = rᴛ1;

        r++;
        i++;
        switch (((any)i).type()) {
        case nint iΔ1ᴛ1: {
            ref var iΔ1 = ref heap(iΔ1ᴛ1, out var ᏑiΔ1);
            var q = ᏑiΔ1;
            q.Value++;
            fs = append(fs, [GoFunc("around.func2")] () => ᏑiΔ1.Value + (nint)r);
            break;
        }}
    }
    return fs;
}

internal static slice<Func<nint>> /*fs*/ received(channel<nint> ch, slice<nint> ns) {
    slice<Func<nint>> fs = default;

    foreach (var _ᴛ1 in range(2)) {
        var chᴛ1 = ch;
        switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when chᴛ1.ꟷᐳ(out var vᴛ4): {
            ref var v = ref heap(vᴛ4, out var Ꮡv);
            var p = Ꮡv;
            p.Value++;
            foreach (var (_, vᴛ1) in range(ns)) {
                var vΔ1 = vᴛ1;

                vΔ1++;
                fs = append(fs, [GoFunc("received.func1")] () => vΔ1);
            }
            fmt.Println(p.Value);
            break;
        }}
    }
    return fs;
}

internal static slice<Func<nint>> /*fs*/ table(slice<any> xs) {
    slice<Func<nint>> fs = default;

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1;

        if (x == nil) {
            x = 9.5D;
        }
        switch (x.type()) {
        case float64 vᴛ5: {
            ref var v = ref heap(vᴛ5, out var Ꮡv);
            var p = Ꮡv;
            p.Value++;
            fs = append(fs, [GoFunc("table.func1")] () => trunc<nint>(Ꮡv.Value));
            break;
        }
        case nint vᴛ6: {
            ref var v = ref heap(vᴛ6, out var Ꮡv);
            var p = Ꮡv;
            p.Value--;
            fs = append(fs, [GoFunc("table.func2")] () => Ꮡv.Value);
            break;
        }}
    }
    return fs;
}

internal static nint /*n*/ receivedInLoop(channel<nint> ch, slice<nint> ns) {
    nint n = default;

    foreach (var (_, vᴛ1) in range(ns)) {
        var k = vᴛ1;

        k *= 10;
        var chᴛ1 = ch;
        switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when chᴛ1.ꟷᐳ(out var vᴛ7): {
            ref var v = ref heap(vᴛ7, out var Ꮡv);
            var p = Ꮡv;
            p.Value += k;
            n += v;
            break;
        }}
    }
    return n;
}

internal static partial void call(slice<Func<nint>> fs) {
    foreach (var (_, f) in range(fs)) {
        fmt.Print(f(), " ");
    }
    fmt.Println();
}

internal static void main() {
    call(inside([(nint)1, (@string)"s", 2.5D, array<nint>([1, 2]), slice<nint>([4, 5])], [1, 2]));
    call(around([1.5D, default]));
    var ch = new channel<nint>(2);
    ch.ᐸꟷ(1);
    ch.ᐸꟷ(2);
    call(received(ch, [1, 2]));
    call(table([1.5D, default, (nint)7]));
    ch.ᐸꟷ(1);
    ch.ᐸꟷ(2);
    fmt.Println(receivedInLoop(ch, [1, 2]));
}

} // end main_package
