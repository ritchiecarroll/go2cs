namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    GoFrame ᒐ = default;
    try {
        slice<Func<nint>> fs = default;
        for (nint i = 0; i < 3; i++) {
            fs = append(fs, [GoFunc("main.func1")] () => i);
        }
        fmt.Println("three-clause closure:", fs[0](), fs[1](), fs[2]());

        slice<ж<@string>> ps = default;
        {
            ref var s = ref heap(new @string(), out var Ꮡs);
            foreach (var (_, vᴛ1) in range(slice<@string>(["a", "b", "c"]))) {
                s = vᴛ1;

                ps = append(ps, Ꮡs);
            }
        }
        fmt.Println("range address:", ps[0].Value, ps[1].Value, ps[2].Value);

        for (nint i = 0; i < 3; i++) {
            defer([GoFunc("main.func2")] () => {
                fmt.Println("deferred closure:", i);
            }, ref ᒐ);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

} // end main_package
