namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() { GoFrame ᒐ = default; try {
    nint count = 0;
    defer([GoFunc("main.func1")] () => {
        fmt.Println("Deferred count (closure):", count);
    }, ref ᒐ);
    count = 10;
    fmt.Println("Count before defer:", count);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
