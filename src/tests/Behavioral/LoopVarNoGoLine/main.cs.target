namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    GoFrame ᒐ = default;
    try {
        slice<Func<nint>> fs = default;
        for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
            var i = iᴛ1;
            fs = append(fs, [GoFunc("main.func1")] () => i);
        }
        fmt.Println("three-clause closure:", fs[0](), fs[1](), fs[2]());

        slice<ж<@string>> ps = default;
        foreach (var (_, vᴛ1) in range(slice<@string>(["a", "b", "c"]))) {
            ref var s = ref heap(new @string(), out var Ꮡs);
            s = vᴛ1;

            ps = append(ps, Ꮡs);
        }
        fmt.Println("range address:", ps[0].Value, ps[1].Value, ps[2].Value);

        for (nint iᴛ2 = 0; iᴛ2 < 3; iᴛ2++) {
            var i = iᴛ2;
            defer([GoFunc("main.func2")] () => {
                fmt.Println("deferred closure:", i);
            }, ref ᒐ);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

} // end main_package
