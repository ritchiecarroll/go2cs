namespace go;

using binary = encoding.binary_package;
using fmt = fmt_package;
using os = os_package;
using runtime = runtime_package;
// import _ "unsafe" (nothing to initialize)
using encoding;

partial class main_package {

/*linkname*/ internal static partial slice<uintptr> runtimeGetAuxv() {
    return runtime.GoLinknameGetAuxv();
}

internal static UntypedInt atPagesz => 6;
internal static UntypedInt atUID => 11;
internal static UntypedInt atHwcap => 16;
internal static UntypedInt atSecure => 23;

internal static (uintptr, bool) find(slice<uintptr> auxv, uintptr tag) {
    for (nint i = 0; i + 1 < len(auxv); i += 2) {
        if (auxv[i] == tag) {
            return (auxv[i + 1], true);
        }
    }

    return (0, false);
}

internal static void main() {
    var auxv = runtimeGetAuxv();

    if (runtime.GOOS != "linux"u8) {
        fmt.Println("pairs:", len(auxv) / 2, "of", len(auxv));
        return;
    }

    var (size, ok) = find(auxv, atPagesz);
    fmt.Println("page size:", ok, (nint)size == os.Getpagesize());

    (var uid, ok) = find(auxv, atUID);
    fmt.Println("user:", ok, (nint)uid == os.Getuid());

    (var secure, ok) = find(auxv, atSecure);
    fmt.Println("secure:", ok, secure);

    (var hwcap, ok) = find(auxv, atHwcap);
    fmt.Println("hardware bits:", ok, hwcap != 0);

    (_, ok) = find(auxv, 0);
    fmt.Println("even:", len(auxv) % 2 == 0, "end mark inside:", ok, "room behind:", cap(auxv) - len(auxv));

    var (raw, err) = os.ReadFile("/proc/self/auxv");
    var same = err == nil && len(raw) >= len(auxv) * 8;

    for (nint i = 0; same && i < len(auxv); i++) {
        same = (uintptr)binary.NativeEndian.Uint64(raw.slice(i * 8)) == auxv[i];
    }

    fmt.Println("same as the kernel's:", same);
}

} // end main_package
