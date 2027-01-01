namespace go;

using fmt = fmt_package;

partial class main_package {

internal static partial void perIterationFile() {
    slice<Func<nint>> fs = default;
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
        fs = append(fs, [GoFunc("perIterationFile.func1")] () => i);
    }
    slice<ж<nint>> ps = default;
    foreach (var (_, vᴛ1) in range(slice<nint>([7, 8, 9]))) {
        ref var v = ref heap(new nint(), out var Ꮡv);
        v = vᴛ1;

        ps = append(ps, Ꮡv);
    }
    fmt.Println("go1.22 file:", fs[0](), fs[1](), fs[2](), ps[0].Value, ps[1].Value, ps[2].Value, ps[0] == ps[2]);

    var ch = new channel<nint>(2);
    ch.ᐸꟷ(4);
    ch.ᐸꟷ(5);
    close(ch);
    nint x = default;
    foreach (var iᴛ2 in ch) {
        x = iᴛ2;
    }
    nint n = default;
    foreach (var iᴛ3 in range(3)) {
        n = iᴛ3;
    }
    fmt.Println("go1.22 file, assigning range:", x, n);
}

} // end main_package
