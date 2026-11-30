namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() { GoFrame ᒐ = default; try {
    fmt.Println("Open file");
    defer(() => fmt.Println("Close file"), ref ᒐ);
    fmt.Println("Write data to file");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
