namespace go;

using fmt = fmt_package;
using os = os_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct mapping /*[]byte*/;

internal static partial void main() { GoFrame ᒐ = default; try {
    UntypedInt part = /* 16 << 20 */ 16777216;
    UntypedInt size = /* 5 << 30 */ 5368709120;
    var (f, _) = os.CreateTemp("", "mapped");
    defer(os.Remove, f.Name(), ref ᒐ);
    f.Truncate(part);
    var (@base, _, e) = syscall.Syscall6(syscall.SYS_MMAP, ((uintptr)0xa0 << 32), size, (uintptr)((uintptr)syscall.PROT_READ | (uintptr)syscall.PROT_WRITE), (uintptr)((uintptr)(UntypedInt)(syscall.MAP_PRIVATE | syscall.MAP_ANONYMOUS) | (uintptr)syscall.MAP_NORESERVE), ~(uintptr)0, 0);
    if (e != 0) {
        fmt.Println(e);
        return;
    }
    for (var off = (uintptr)0; off < size; off += part) {
        var (_, _, eΔ1) = syscall.Syscall6(syscall.SYS_MMAP, @base + off, part, (uintptr)((uintptr)syscall.PROT_READ | (uintptr)syscall.PROT_WRITE), (uintptr)((uintptr)syscall.MAP_SHARED | (uintptr)syscall.MAP_FIXED), f.Fd(), 0); if (eΔ1 != 0) {
            fmt.Println(eΔ1);
            return;
        }
    }
    var b = @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)@base), size);
    var bʗ1 = b;
    [GoFunc("main.func1")] void set(byte v) {
        for (nint i = 0; i < part; i++) {
            bʗ1[i] = v;
        }
    }
    set(3);
    fmt.Println(len(b), b[unchecked((nint)(5368709119L))]);
    fmt.Println("copy", copy(b[(int)(part)..], b.slice(0, unchecked((nint)(3221225472L)))), b[7]);
    fmt.Println("copy named", copy(((mapping)b)[(int)(part)..], ((mapping)b).slice(0, unchecked((nint)(3221225472L)))), b[7]);
    var t = appendꓸꓸꓸ(b[..(int)(1 << 30)], b.slice(unchecked((nint)(2147483648L))));
    fmt.Println("append", len(t), cap(t), t[len(t) - 1]);
    clear(b[(int)(1 << 30)..]);
    fmt.Println("clear", b[0], b[part - 1]);
    set(4);
    clear(((mapping)b)[(int)(1 << 30)..]);
    fmt.Println("clear named", b[0], b[part - 1]);
    set(5);
    t = appendꓸꓸꓸ(b[..(int)(1 << 20)], makeꓸꓸꓸ<byte>(unchecked((nint)(3221225472L))));
    fmt.Println("append zeros", len(t), b[0], b[(1 << 20) - 1], b[part - 1]);
    fmt.Println("done");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
