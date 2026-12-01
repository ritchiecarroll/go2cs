namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static void threeClauseClosure() {
    slice<Func<nint>> fs = default;
    for (nint i = 0; i < 3; i++) {
        fs = append(fs, [GoFunc("threeClauseClosure.func1")] () => i);
    }
    slice<nint> r = default;
    foreach (var (_, f) in range(fs)) {
        r = append(r, f());
    }
    fmt.Println("three-clause closure:", r);
}

internal static void threeClauseAddress() {
    slice<ж<nint>> ps = default;
    {
        ref var i = ref heap<nint>(out var Ꮡi);
        for (i = 0; i < 3; i++) {
            ps = append(ps, Ꮡi);
        }
    }
    fmt.Println("three-clause address:", ps[0].Value, ps[1].Value, ps[2].Value, ps[0] == ps[2]);
}

internal static void threeClauseBodyWrite() {
    slice<Func<nint>> fs = default;
    for (nint i = 0; i < 9; i++) {
        fs = append(fs, [GoFunc("threeClauseBodyWrite.func1")] () => i);
        i += 2;
    }
    slice<nint> r = default;
    foreach (var (_, f) in range(fs)) {
        r = append(r, f());
    }
    fmt.Println("three-clause body write:", r);
}

internal static void threeClauseLabeled() {
    slice<Func<@string>> fs = default;
outer:
    for (nint i = 0; i < 3; i++) {
        for (nint j = 0; j < 3; j++) {
            if (j == 2) {
                goto continue_outer;
            }
            fs = append(fs, [GoFunc("threeClauseLabeled.func1")] () => fmt.Sprint(i, j));
        }
continue_outer:;
    }
break_outer:;
    slice<@string> r = default;
    foreach (var (_, f) in range(fs)) {
        r = append(r, f());
    }
    fmt.Println("three-clause labeled:", strings.Join(r, " "));
}

internal static void deferredClosures() {
    GoFrame ᒐ = default;
    try {
        for (nint i = 0; i < 3; i++) {
            defer([GoFunc("deferredClosures.func1")] () => {
                fmt.Print(" defer-closure ", i);
            }, ref ᒐ);
        }
        for (nint i = 0; i < 3; i++) {
            defer(ᴛ1 => fmt.Print(" defer-arg ", ᴛ1), i, ref ᒐ);
        }
        fmt.Print("deferred:");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goroutineCapture() {
    var start = new channel<EmptyStruct>(0);
    var done = new channel<nint>(0);
    for (nint i = 0; i < 3; i++) {
        var doneʗ1 = done;
        var startʗ1 = start;
        goǃ([GoFunc("goroutineCapture.func1")] () => {
            ᐸꟷ(startʗ1);
            doneʗ1.ᐸꟷ(i);
        });
    }
    close(start);
    var r = slice<nint>([ᐸꟷ(done), ᐸꟷ(done), ᐸꟷ(done)]);
    fmt.Println("goroutine capture:", r);
}

internal static void rangeSliceClosure() {
    slice<Func<@string>> fs = default;
    {
        nint i = default;
        @string s = default;
        foreach (var (iᴛ1, vᴛ1) in range(slice<@string>(["a", "b", "c"]))) {
            i = iᴛ1;
            s = vᴛ1;

            fs = append(fs, [GoFunc("rangeSliceClosure.func1")] () => fmt.Sprint(i, s));
        }
    }
    slice<@string> r = default;
    foreach (var (_, f) in range(fs)) {
        r = append(r, f());
    }
    fmt.Println("range slice closure:", strings.Join(r, " "));
}

internal static void rangeSliceAddress() {
    slice<ж<nint>> ps = default;
    {
        ref var v = ref heap(new nint(), out var Ꮡv);
        foreach (var (_, vᴛ1) in range(slice<nint>([7, 8, 9]))) {
            v = vᴛ1;

            ps = append(ps, Ꮡv);
        }
    }
    fmt.Println("range slice address:", ps[0].Value, ps[1].Value, ps[2].Value, ps[0] == ps[2]);
}

internal static void rangeArrayAndString() {
    slice<Func<nint>> fs = default;
    {
        nint v = default;
        foreach (var (_, vᴛ1) in range(array<nint>([4, 5, 6]))) {
            v = vᴛ1;

            fs = append(fs, [GoFunc("rangeArrayAndString.func1")] () => v);
        }
    }
    {
        nint i = default;
        foreach (var (iᴛ1, _) in (@string)"xyz") {
            i = iᴛ1;

            fs = append(fs, [GoFunc("rangeArrayAndString.func2")] () => i);
        }
    }
    slice<ж<rune>> ps = default;
    {
        ref var c = ref heap(new rune(), out var Ꮡc);
        foreach (var (_, rᴛ1) in (@string)"hé!") {
            c = rᴛ1;

            ps = append(ps, Ꮡc);
        }
    }
    slice<nint> r = default;
    foreach (var (_, f) in range(fs)) {
        r = append(r, f());
    }
    fmt.Println("range array and string:", r, (@string)(ps[0].Value), ps[0] == ps[1]);
}

internal static void rangeMapAndChan() {
    var m = new map<@string, nint>{["k"] = 1};
    slice<Func<@string>> fs = default;
    {
        @string k = default;
        nint v = default;
        foreach (var (kᴛ1, vᴛ1) in m) {
            k = kᴛ1;
            v = vᴛ1;

            fs = append(fs, [GoFunc("rangeMapAndChan.func1")] () => fmt.Sprint(k, v));
        }
    }
    var ch = new channel<nint>(3);
    ch.ᐸꟷ(1);
    ch.ᐸꟷ(2);
    ch.ᐸꟷ(3);
    close(ch);
    slice<ж<nint>> ps = default;
    {
        ref var x = ref heap(new nint(), out var Ꮡx);
        foreach (var iᴛ1 in ch) {
            x = iᴛ1;
            ps = append(ps, Ꮡx);
        }
    }
    fmt.Println("range map and chan:", fs[0](), ps[0].Value, ps[2].Value, ps[0] == ps[2]);
}

internal static void rangeBodyWrite() {
    slice<Func<nint>> fs = default;
    {
        nint v = default;
        foreach (var (_, vᴛ1) in range(slice<nint>([1, 2, 3]))) {
            v = vᴛ1;

            v *= 10;
            fs = append(fs, [GoFunc("rangeBodyWrite.func1")] () => v);
        }
    }
    fmt.Println("range body write:", fs[0](), fs[1](), fs[2]());
}

internal static void sameNameSiblings() {
    slice<Func<nint>> fs = default;
    for (nint i = 0; i < 2; i++) {
        fs = append(fs, [GoFunc("sameNameSiblings.func1")] () => i);
    }
    for (nint i = 10; i < 12; i++) {
        fs = append(fs, [GoFunc("sameNameSiblings.func2")] () => i);
    }
    {
        nint i = default;
        foreach (var (_, vᴛ1) in range(slice<nint>([20, 21]))) {
            i = vᴛ1;

            fs = append(fs, [GoFunc("sameNameSiblings.func3")] () => i);
        }
    }
    slice<nint> r = default;
    foreach (var (_, f) in range(fs)) {
        r = append(r, f());
    }
    fmt.Println("same-name siblings:", r);
}

internal static void main() {
    threeClauseClosure();
    threeClauseAddress();
    threeClauseBodyWrite();
    threeClauseLabeled();
    deferredClosures();
    fmt.Println();
    goroutineCapture();
    rangeSliceClosure();
    rangeSliceAddress();
    rangeArrayAndString();
    rangeMapAndChan();
    rangeBodyWrite();
    sameNameSiblings();
    perIterationFile();
}

} // end main_package
