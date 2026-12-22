namespace go;

using fmt = fmt_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

/*linkname*/ internal static partial error syscall_getsockopt(nint s, nint level, nint name, @unsafe.Pointer val, ж<uint32> vallen) {
    return syscall.GoLinknameGetsockopt(s, level, name, val, vallen);
}

/*linkname*/ internal static partial error syscall_setsockopt(nint s, nint level, nint name, @unsafe.Pointer val, uintptr vallen) {
    return syscall.GoLinknameSetsockopt(s, level, name, val, (uintptr)vallen);
}

internal static (nint, error) getsockopt(uintptr s, nint level, nint name, slice<byte> b) {
    ref var l = ref heap<uint32>((uint32)len(b), out var Ꮡl);
    var err = syscall_getsockopt((nint)s, level, name, @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), Ꮡl);
    return ((nint)l, err);
}

internal static error setsockopt(uintptr s, nint level, nint name, slice<byte> b) {
    return syscall_setsockopt((nint)s, level, name, @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), (uintptr)len(b));
}

internal static void main() { GoFrame ᒐ = default; try {
    var (fd, err) = syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0);
    if (err != nil) {
        fmt.Println("socket:", err);
        return;
    }
    defer(syscall.Close, fd, ref ᒐ);

    foreach (var (_, ttl) in range(slice<byte>([1, 77, 255]))) {
        var errΔ1 = setsockopt((uintptr)fd, syscall.IPPROTO_IP, syscall.IP_TTL, [ttl, 0, 0, 0]); if (errΔ1 != nil) {
            fmt.Println("set:", errΔ1);
            return;
        }

        var bΔ1 = new slice<byte>(4);
        var (nΔ1, errΔ2) = getsockopt((uintptr)fd, syscall.IPPROTO_IP, syscall.IP_TTL, bΔ1);
        fmt.Println("ttl", ttl, "read back", nΔ1, bΔ1, errΔ2);
    }

    var b = new slice<byte>(16);
    (var n, err) = getsockopt((uintptr)fd, syscall.SOL_SOCKET, syscall.SO_TYPE, b);
    fmt.Println("type", n, b[0] == syscall.SOCK_DGRAM, err);

    (n, err) = getsockopt(~(uintptr)0, syscall.SOL_SOCKET, syscall.SO_TYPE, b);
    fmt.Println("bad descriptor:", n, err, AreEqual(err, syscall.EBADF));
    fmt.Println("bad descriptor:", setsockopt(~(uintptr)0, syscall.IPPROTO_IP, syscall.IP_TTL, b[..4]));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
