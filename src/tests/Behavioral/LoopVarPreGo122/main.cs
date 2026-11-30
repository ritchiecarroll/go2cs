namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static void threeClauseClosure() {
    slice<Func<nint>> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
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
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = iᴛ1;
        ps = append(ps, Ꮡi);
        iᴛ1 = i;
    }
    fmt.Println("three-clause address:", ps[0].Value, ps[1].Value, ps[2].Value, ps[0] == ps[2]);
}

internal static void threeClauseBodyWrite() {
    slice<Func<nint>> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 9; iᴛ1++) {
        var i = iᴛ1;
        fs = append(fs, [GoFunc("threeClauseBodyWrite.func1")] () => i);
        i += 2;
        iᴛ1 = i;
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
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
        for (nint jᴛ1 = 0; jᴛ1 < 3; jᴛ1++) {
            var j = jᴛ1;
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
        for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
            var i = iᴛ1;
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
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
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
    foreach (var (i, s) in range(slice<@string>(["a", "b", "c"]))) {
        fs = append(fs, [GoFunc("rangeSliceClosure.func1")] () => fmt.Sprint(i, s));
    }
    slice<@string> r = default;
    foreach (var (_, f) in range(fs)) {
        r = append(r, f());
    }
    fmt.Println("range slice closure:", strings.Join(r, " "));
}

internal static void rangeSliceAddress() {
    slice<ж<nint>> ps = default;
    foreach (var (_, vᴛ1) in range(slice<nint>([7, 8, 9]))) {
        ref var v = ref heap(new nint(), out var Ꮡv);
        v = vᴛ1;

        ps = append(ps, Ꮡv);
    }
    fmt.Println("range slice address:", ps[0].Value, ps[1].Value, ps[2].Value, ps[0] == ps[2]);
}

internal static void rangeArrayAndString() {
    slice<Func<nint>> fs = default;
    foreach (var (_, v) in range(array<nint>([4, 5, 6]))) {
        fs = append(fs, [GoFunc("rangeArrayAndString.func1")] () => v);
    }
    foreach (var (i, _) in (@string)"xyz") {
        fs = append(fs, [GoFunc("rangeArrayAndString.func2")] () => i);
    }
    slice<ж<rune>> ps = default;
    foreach (var (_, rᴛ1) in (@string)"hé!") {
        ref var c = ref heap(new rune(), out var Ꮡc);
        c = rᴛ1;

        ps = append(ps, Ꮡc);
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
    foreach (var (k, v) in m) {
        fs = append(fs, [GoFunc("rangeMapAndChan.func1")] () => fmt.Sprint(k, v));
    }
    var ch = new channel<nint>(3);
    ch.ᐸꟷ(1);
    ch.ᐸꟷ(2);
    ch.ᐸꟷ(3);
    close(ch);
    slice<ж<nint>> ps = default;
    foreach (var iᴛ1 in ch) {
        ref var x = ref heap(new nint(), out var Ꮡx);
        x = iᴛ1;

        ps = append(ps, Ꮡx);
    }
    fmt.Println("range map and chan:", fs[0](), ps[0].Value, ps[2].Value, ps[0] == ps[2]);
}

internal static void rangeBodyWrite() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<nint>([1, 2, 3]))) {
        var v = vᴛ1;

        v *= 10;
        fs = append(fs, [GoFunc("rangeBodyWrite.func1")] () => v);
    }
    fmt.Println("range body write:", fs[0](), fs[1](), fs[2]());
}

internal static void sameNameSiblings() {
    slice<Func<nint>> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 2; iᴛ1++) {
        var i = iᴛ1;
        fs = append(fs, [GoFunc("sameNameSiblings.func1")] () => i);
    }
    for (nint iᴛ2 = 10; iᴛ2 < 12; iᴛ2++) {
        var i = iᴛ2;
        fs = append(fs, [GoFunc("sameNameSiblings.func2")] () => i);
    }
    foreach (var (_, i) in range(slice<nint>([20, 21]))) {
        fs = append(fs, [GoFunc("sameNameSiblings.func3")] () => i);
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
