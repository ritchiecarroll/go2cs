namespace go.golang.org.x.sys;

using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class unix_package {

internal static syscall.Errno _ᴛ1ʗ;

internal static (nint n, error err) getgroups(nint ngid, ж<_Gid_t> gid) {
    nint n = default;
    error err = default;

    var (r0, _, e1) = syscall_rawSyscall(libc_getgroups_trampoline_addr, (uintptr)ngid, (uintptr)gid, 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_getgroups_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getgroups", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ setgroups(nint ngid, ж<_Gid_t> gid) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_setgroups_trampoline_addr, (uintptr)ngid, (uintptr)gid, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setgroups_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setgroups", "/usr/lib/libSystem.B.dylib");

internal static (nint wpid, error err) wait4(nint pid, ж<_C_int> wstatus, nint options, ж<Rusage> rusage) {
    nint wpid = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall6(libc_wait4_trampoline_addr, (uintptr)pid, (uintptr)wstatus, (uintptr)options, (uintptr)rusage, 0, 0);
    wpid = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (wpid, err);
}

internal static uintptr libc_wait4_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("wait4", "/usr/lib/libSystem.B.dylib");

internal static (nint fd, error err) accept(nint s, ж<RawSockaddrAny> rsa, ж<_Socklen> addrlen) {
    nint fd = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_accept_trampoline_addr, (uintptr)s, (uintptr)rsa, (uintptr)addrlen);
    fd = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (fd, err);
}

internal static uintptr libc_accept_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("accept", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ bind(nint s, @unsafe.Pointer addr, _Socklen addrlen) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_bind_trampoline_addr, (uintptr)s, (uintptr)addr, (uintptr)addrlen);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_bind_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("bind", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ connect(nint s, @unsafe.Pointer addr, _Socklen addrlen) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_connect_trampoline_addr, (uintptr)s, (uintptr)addr, (uintptr)addrlen);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_connect_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("connect", "/usr/lib/libSystem.B.dylib");

internal static (nint fd, error err) socket(nint domain, nint typ, nint proto) {
    nint fd = default;
    error err = default;

    var (r0, _, e1) = syscall_rawSyscall(libc_socket_trampoline_addr, (uintptr)domain, (uintptr)typ, (uintptr)proto);
    fd = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (fd, err);
}

internal static uintptr libc_socket_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("socket", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ getsockopt(nint s, nint level, nint name, @unsafe.Pointer val, ж<_Socklen> vallen) {
    error err = default;

    var (_, _, e1) = syscall_syscall6(libc_getsockopt_trampoline_addr, (uintptr)s, (uintptr)level, (uintptr)name, (uintptr)val, (uintptr)vallen, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_getsockopt_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getsockopt", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ setsockopt(nint s, nint level, nint name, @unsafe.Pointer val, uintptr vallen) {
    error err = default;

    var (_, _, e1) = syscall_syscall6(libc_setsockopt_trampoline_addr, (uintptr)s, (uintptr)level, (uintptr)name, (uintptr)val, (uintptr)vallen, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setsockopt_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setsockopt", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ getpeername(nint fd, ж<RawSockaddrAny> rsa, ж<_Socklen> addrlen) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_getpeername_trampoline_addr, (uintptr)fd, (uintptr)rsa, (uintptr)addrlen);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_getpeername_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getpeername", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ getsockname(nint fd, ж<RawSockaddrAny> rsa, ж<_Socklen> addrlen) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_getsockname_trampoline_addr, (uintptr)fd, (uintptr)rsa, (uintptr)addrlen);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_getsockname_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getsockname", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Shutdown(nint s, nint how) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_shutdown_trampoline_addr, (uintptr)s, (uintptr)how, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_shutdown_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("shutdown", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ socketpair(nint domain, nint typ, nint proto, /*[2]*/ ж<array<int32>> fd) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall6(libc_socketpair_trampoline_addr, (uintptr)domain, (uintptr)typ, (uintptr)proto, (uintptr)fd, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_socketpair_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("socketpair", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) recvfrom(nint fd, slice<byte> p, nint flags, ж<RawSockaddrAny> from, ж<_Socklen> fromlen) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(p) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(p, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall6(libc_recvfrom_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(p), (uintptr)flags, (uintptr)from, (uintptr)fromlen);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_recvfrom_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("recvfrom", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ sendto(nint s, slice<byte> buf, nint flags, @unsafe.Pointer to, _Socklen addrlen) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(buf) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall6(libc_sendto_trampoline_addr, (uintptr)s, (uintptr)_p0, (uintptr)len(buf), (uintptr)flags, (uintptr)to, (uintptr)addrlen);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_sendto_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("sendto", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) recvmsg(nint s, ж<Msghdr> msg, nint flags) {
    nint n = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_recvmsg_trampoline_addr, (uintptr)s, (uintptr)msg, (uintptr)flags);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_recvmsg_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("recvmsg", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) sendmsg(nint s, ж<Msghdr> msg, nint flags) {
    nint n = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_sendmsg_trampoline_addr, (uintptr)s, (uintptr)msg, (uintptr)flags);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_sendmsg_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("sendmsg", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) kevent(nint kq, @unsafe.Pointer change, nint nchange, @unsafe.Pointer @event, nint nevent, ж<Timespec> timeout) {
    nint n = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall6(libc_kevent_trampoline_addr, (uintptr)kq, (uintptr)change, (uintptr)nchange, (uintptr)@event, (uintptr)nevent, (uintptr)timeout);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_kevent_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("kevent", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ utimes(@string path, /*[2]*/ ж<array<Timeval>> timeval) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_utimes_trampoline_addr, (uintptr)_p0, (uintptr)timeval, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_utimes_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("utimes", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ futimes(nint fd, /*[2]*/ ж<array<Timeval>> timeval) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_futimes_trampoline_addr, (uintptr)fd, (uintptr)timeval, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_futimes_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("futimes", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) poll(ж<PollFd> fds, nint nfds, nint timeout) {
    nint n = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_poll_trampoline_addr, (uintptr)fds, (uintptr)nfds, (uintptr)timeout);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_poll_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("poll", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Madvise(slice<byte> b, nint behav) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(b) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall(libc_madvise_trampoline_addr, (uintptr)_p0, (uintptr)len(b), (uintptr)behav);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_madvise_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("madvise", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mlock(slice<byte> b) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(b) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall(libc_mlock_trampoline_addr, (uintptr)_p0, (uintptr)len(b), 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mlock_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mlock", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mlockall(nint flags) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_mlockall_trampoline_addr, (uintptr)flags, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mlockall_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mlockall", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mprotect(slice<byte> b, nint prot) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(b) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall(libc_mprotect_trampoline_addr, (uintptr)_p0, (uintptr)len(b), (uintptr)prot);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mprotect_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mprotect", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Msync(slice<byte> b, nint flags) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(b) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall(libc_msync_trampoline_addr, (uintptr)_p0, (uintptr)len(b), (uintptr)flags);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_msync_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("msync", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Munlock(slice<byte> b) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(b) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall(libc_munlock_trampoline_addr, (uintptr)_p0, (uintptr)len(b), 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_munlock_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("munlock", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Munlockall() {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_munlockall_trampoline_addr, 0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_munlockall_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("munlockall", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ closedir(uintptr dir) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_closedir_trampoline_addr, (uintptr)dir, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_closedir_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("closedir", "/usr/lib/libSystem.B.dylib");

internal static Errno /*res*/ readdir_r(uintptr dir, ж<Dirent> entry, ж<ж<Dirent>> result) {
    Errno res = default;

    var (r0, _, _) = syscall_syscall(libc_readdir_r_trampoline_addr, (uintptr)dir, (uintptr)entry, (uintptr)result);
    res = (Errno)r0;
    return res;
}

internal static uintptr libc_readdir_r_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("readdir_r", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ pipe(/*[2]*/ ж<array<int32>> p) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_pipe_trampoline_addr, (uintptr)p, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_pipe_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("pipe", "/usr/lib/libSystem.B.dylib");

internal static (nint sz, error err) getxattr(@string path, @string attr, ж<byte> dest, nint size, uint32 position, nint options) {
    nint sz = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return (sz, err);
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(attr);
    if (err != nil) {
        return (sz, err);
    }
    var (r0, _, e1) = syscall_syscall6(libc_getxattr_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)dest, (uintptr)size, (uintptr)position, (uintptr)options);
    sz = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (sz, err);
}

internal static uintptr libc_getxattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getxattr", "/usr/lib/libSystem.B.dylib");

internal static (nint sz, error err) fgetxattr(nint fd, @string attr, ж<byte> dest, nint size, uint32 position, nint options) {
    nint sz = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(attr);
    if (err != nil) {
        return (sz, err);
    }
    var (r0, _, e1) = syscall_syscall6(libc_fgetxattr_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)dest, (uintptr)size, (uintptr)position, (uintptr)options);
    sz = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (sz, err);
}

internal static uintptr libc_fgetxattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fgetxattr", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ setxattr(@string path, @string attr, ж<byte> data, nint size, uint32 position, nint options) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(attr);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_setxattr_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)data, (uintptr)size, (uintptr)position, (uintptr)options);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setxattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setxattr", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ fsetxattr(nint fd, @string attr, ж<byte> data, nint size, uint32 position, nint options) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(attr);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_fsetxattr_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)data, (uintptr)size, (uintptr)position, (uintptr)options);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fsetxattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fsetxattr", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ removexattr(@string path, @string attr, nint options) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(attr);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_removexattr_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)options);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_removexattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("removexattr", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ fremovexattr(nint fd, @string attr, nint options) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(attr);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_fremovexattr_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)options);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fremovexattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fremovexattr", "/usr/lib/libSystem.B.dylib");

internal static (nint sz, error err) listxattr(@string path, ж<byte> dest, nint size, nint options) {
    nint sz = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return (sz, err);
    }
    var (r0, _, e1) = syscall_syscall6(libc_listxattr_trampoline_addr, (uintptr)_p0, (uintptr)dest, (uintptr)size, (uintptr)options, 0, 0);
    sz = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (sz, err);
}

internal static uintptr libc_listxattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("listxattr", "/usr/lib/libSystem.B.dylib");

internal static (nint sz, error err) flistxattr(nint fd, ж<byte> dest, nint size, nint options) {
    nint sz = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall6(libc_flistxattr_trampoline_addr, (uintptr)fd, (uintptr)dest, (uintptr)size, (uintptr)options, 0, 0);
    sz = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (sz, err);
}

internal static uintptr libc_flistxattr_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("flistxattr", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ utimensat(nint dirfd, @string path, /*[2]*/ ж<array<Timespec>> times, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_utimensat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)times, (uintptr)flags, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_utimensat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("utimensat", "/usr/lib/libSystem.B.dylib");

internal static (nint val, error err) fcntl(nint fd, nint cmd, nint arg) {
    nint val = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_fcntl_trampoline_addr, (uintptr)fd, (uintptr)cmd, (uintptr)arg);
    val = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (val, err);
}

internal static uintptr libc_fcntl_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fcntl", "/usr/lib/libSystem.B.dylib");

internal static (nint val, error err) fcntlPtr(nint fd, nint cmd, @unsafe.Pointer arg) {
    nint val = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_fcntl_trampoline_addr, (uintptr)fd, (uintptr)cmd, (uintptr)arg);
    val = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (val, err);
}

internal static error /*err*/ kill(nint pid, nint signum, nint posix) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_kill_trampoline_addr, (uintptr)pid, (uintptr)signum, (uintptr)posix);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_kill_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("kill", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ ioctl(nint fd, nuint req, uintptr arg) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_ioctl_trampoline_addr, (uintptr)fd, (uintptr)req, (uintptr)arg);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_ioctl_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("ioctl", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ ioctlPtr(nint fd, nuint req, @unsafe.Pointer arg) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_ioctl_trampoline_addr, (uintptr)fd, (uintptr)req, (uintptr)arg);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static error /*err*/ renamexNp(@string from, @string to, uint32 flag) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(from);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(to);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_renamex_np_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)flag);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_renamex_np_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("renamex_np", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ renameatxNp(nint fromfd, @string from, nint tofd, @string to, uint32 flag) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(from);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(to);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_renameatx_np_trampoline_addr, (uintptr)fromfd, (uintptr)_p0, (uintptr)tofd, (uintptr)_p1, (uintptr)flag, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_renameatx_np_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("renameatx_np", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ sysctl(slice<_C_int> mib, ж<byte> old, ж<uintptr> oldlen, ж<byte> @new, uintptr newlen) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(mib) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(mib, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall6(libc_sysctl_trampoline_addr, (uintptr)_p0, (uintptr)len(mib), (uintptr)old, (uintptr)oldlen, (uintptr)@new, (uintptr)newlen);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_sysctl_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("sysctl", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ pthread_chdir_np(@string path) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_pthread_chdir_np_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_pthread_chdir_np_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("pthread_chdir_np", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ pthread_fchdir_np(nint fd) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_pthread_fchdir_np_trampoline_addr, (uintptr)fd, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_pthread_fchdir_np_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("pthread_fchdir_np", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ connectx(nint fd, ж<SaEndpoints> endpoints, SaeAssocID associd, uint32 flags, slice<Iovec> iov, ж<uintptr> n, ж<SaeConnID> connid) {
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(iov) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(iov, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall9(libc_connectx_trampoline_addr, (uintptr)fd, (uintptr)endpoints, (uintptr)associd, (uintptr)flags, (uintptr)_p0, (uintptr)len(iov), (uintptr)n, (uintptr)connid, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_connectx_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("connectx", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ sendfile(nint infd, nint outfd, int64 offset, ж<int64> len, @unsafe.Pointer hdtr, nint flags) {
    error err = default;

    var (_, _, e1) = syscall_syscall6(libc_sendfile_trampoline_addr, (uintptr)infd, (uintptr)outfd, (uintptr)offset, (uintptr)len, (uintptr)hdtr, (uintptr)flags);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_sendfile_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("sendfile", "/usr/lib/libSystem.B.dylib");

internal static (uintptr ret, error err) shmat(nint id, uintptr addr, nint flag) {
    uintptr ret = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_shmat_trampoline_addr, (uintptr)id, (uintptr)addr, (uintptr)flag);
    ret = (uintptr)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (ret, err);
}

internal static uintptr libc_shmat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("shmat", "/usr/lib/libSystem.B.dylib");

internal static (nint result, error err) shmctl(nint id, nint cmd, ж<SysvShmDesc> buf) {
    nint result = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_shmctl_trampoline_addr, (uintptr)id, (uintptr)cmd, (uintptr)buf);
    result = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (result, err);
}

internal static uintptr libc_shmctl_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("shmctl", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ shmdt(uintptr addr) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_shmdt_trampoline_addr, (uintptr)addr, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_shmdt_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("shmdt", "/usr/lib/libSystem.B.dylib");

internal static (nint id, error err) shmget(nint key, nint size, nint flag) {
    nint id = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_shmget_trampoline_addr, (uintptr)key, (uintptr)size, (uintptr)flag);
    id = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (id, err);
}

internal static uintptr libc_shmget_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("shmget", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Access(@string path, uint32 mode) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_access_trampoline_addr, (uintptr)_p0, (uintptr)mode, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_access_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("access", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Adjtime(ж<Timeval> delta, ж<Timeval> olddelta) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_adjtime_trampoline_addr, (uintptr)delta, (uintptr)olddelta, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_adjtime_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("adjtime", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Chdir(@string path) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_chdir_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_chdir_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("chdir", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Chflags(@string path, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_chflags_trampoline_addr, (uintptr)_p0, (uintptr)flags, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_chflags_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("chflags", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Chmod(@string path, uint32 mode) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_chmod_trampoline_addr, (uintptr)_p0, (uintptr)mode, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_chmod_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("chmod", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Chown(@string path, nint uid, nint gid) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_chown_trampoline_addr, (uintptr)_p0, (uintptr)uid, (uintptr)gid);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_chown_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("chown", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Chroot(@string path) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_chroot_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_chroot_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("chroot", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ ClockGettime(int32 clockid, ж<Timespec> time) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_clock_gettime_trampoline_addr, (uintptr)clockid, (uintptr)time, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_clock_gettime_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("clock_gettime", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Close(nint fd) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_close_trampoline_addr, (uintptr)fd, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_close_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("close", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Clonefile(@string src, @string dst, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(src);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(dst);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_clonefile_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)flags);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_clonefile_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("clonefile", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Clonefileat(nint srcDirfd, @string src, nint dstDirfd, @string dst, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(src);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(dst);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_clonefileat_trampoline_addr, (uintptr)srcDirfd, (uintptr)_p0, (uintptr)dstDirfd, (uintptr)_p1, (uintptr)flags, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_clonefileat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("clonefileat", "/usr/lib/libSystem.B.dylib");

public static (nint nfd, error err) Dup(nint fd) {
    nint nfd = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_dup_trampoline_addr, (uintptr)fd, 0, 0);
    nfd = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (nfd, err);
}

internal static uintptr libc_dup_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("dup", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Dup2(nint from, nint to) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_dup2_trampoline_addr, (uintptr)from, (uintptr)to, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_dup2_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("dup2", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Exchangedata(@string path1, @string path2, nint options) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path1);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(path2);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_exchangedata_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)options);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_exchangedata_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("exchangedata", "/usr/lib/libSystem.B.dylib");

public static void Exit(nint code) {
    syscall_syscall(libc_exit_trampoline_addr, (uintptr)code, 0, 0);
    return;
}

internal static uintptr libc_exit_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("exit", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Faccessat(nint dirfd, @string path, uint32 mode, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_faccessat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)mode, (uintptr)flags, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_faccessat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("faccessat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fchdir(nint fd) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_fchdir_trampoline_addr, (uintptr)fd, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fchdir_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fchdir", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fchflags(nint fd, nint flags) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_fchflags_trampoline_addr, (uintptr)fd, (uintptr)flags, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fchflags_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fchflags", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fchmod(nint fd, uint32 mode) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_fchmod_trampoline_addr, (uintptr)fd, (uintptr)mode, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fchmod_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fchmod", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fchmodat(nint dirfd, @string path, uint32 mode, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_fchmodat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)mode, (uintptr)flags, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fchmodat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fchmodat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fchown(nint fd, nint uid, nint gid) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_fchown_trampoline_addr, (uintptr)fd, (uintptr)uid, (uintptr)gid);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fchown_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fchown", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fchownat(nint dirfd, @string path, nint uid, nint gid, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_fchownat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)uid, (uintptr)gid, (uintptr)flags, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fchownat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fchownat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fclonefileat(nint srcDirfd, nint dstDirfd, @string dst, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(dst);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_fclonefileat_trampoline_addr, (uintptr)srcDirfd, (uintptr)dstDirfd, (uintptr)_p0, (uintptr)flags, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fclonefileat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fclonefileat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Flock(nint fd, nint how) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_flock_trampoline_addr, (uintptr)fd, (uintptr)how, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_flock_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("flock", "/usr/lib/libSystem.B.dylib");

public static (nint val, error err) Fpathconf(nint fd, nint name) {
    nint val = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_fpathconf_trampoline_addr, (uintptr)fd, (uintptr)name, 0);
    val = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (val, err);
}

internal static uintptr libc_fpathconf_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fpathconf", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fsync(nint fd) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_fsync_trampoline_addr, (uintptr)fd, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fsync_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fsync", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Ftruncate(nint fd, int64 length) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_ftruncate_trampoline_addr, (uintptr)fd, (uintptr)length, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_ftruncate_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("ftruncate", "/usr/lib/libSystem.B.dylib");

public static (nint n, error err) Getcwd(slice<byte> buf) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(buf) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall(libc_getcwd_trampoline_addr, (uintptr)_p0, (uintptr)len(buf), 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_getcwd_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getcwd", "/usr/lib/libSystem.B.dylib");

public static nint /*size*/ Getdtablesize() {
    nint size = default;

    var (r0, _, _) = syscall_syscall(libc_getdtablesize_trampoline_addr, 0, 0, 0);
    size = (nint)r0;
    return size;
}

internal static uintptr libc_getdtablesize_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getdtablesize", "/usr/lib/libSystem.B.dylib");

public static nint /*egid*/ Getegid() {
    nint egid = default;

    var (r0, _, _) = syscall_rawSyscall(libc_getegid_trampoline_addr, 0, 0, 0);
    egid = (nint)r0;
    return egid;
}

internal static uintptr libc_getegid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getegid", "/usr/lib/libSystem.B.dylib");

public static nint /*uid*/ Geteuid() {
    nint uid = default;

    var (r0, _, _) = syscall_rawSyscall(libc_geteuid_trampoline_addr, 0, 0, 0);
    uid = (nint)r0;
    return uid;
}

internal static uintptr libc_geteuid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("geteuid", "/usr/lib/libSystem.B.dylib");

public static nint /*gid*/ Getgid() {
    nint gid = default;

    var (r0, _, _) = syscall_rawSyscall(libc_getgid_trampoline_addr, 0, 0, 0);
    gid = (nint)r0;
    return gid;
}

internal static uintptr libc_getgid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getgid", "/usr/lib/libSystem.B.dylib");

public static (nint pgid, error err) Getpgid(nint pid) {
    nint pgid = default;
    error err = default;

    var (r0, _, e1) = syscall_rawSyscall(libc_getpgid_trampoline_addr, (uintptr)pid, 0, 0);
    pgid = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (pgid, err);
}

internal static uintptr libc_getpgid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getpgid", "/usr/lib/libSystem.B.dylib");

public static nint /*pgrp*/ Getpgrp() {
    nint pgrp = default;

    var (r0, _, _) = syscall_rawSyscall(libc_getpgrp_trampoline_addr, 0, 0, 0);
    pgrp = (nint)r0;
    return pgrp;
}

internal static uintptr libc_getpgrp_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getpgrp", "/usr/lib/libSystem.B.dylib");

public static nint /*pid*/ Getpid() {
    nint pid = default;

    var (r0, _, _) = syscall_rawSyscall(libc_getpid_trampoline_addr, 0, 0, 0);
    pid = (nint)r0;
    return pid;
}

internal static uintptr libc_getpid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getpid", "/usr/lib/libSystem.B.dylib");

public static nint /*ppid*/ Getppid() {
    nint ppid = default;

    var (r0, _, _) = syscall_rawSyscall(libc_getppid_trampoline_addr, 0, 0, 0);
    ppid = (nint)r0;
    return ppid;
}

internal static uintptr libc_getppid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getppid", "/usr/lib/libSystem.B.dylib");

public static (nint prio, error err) Getpriority(nint which, nint who) {
    nint prio = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_getpriority_trampoline_addr, (uintptr)which, (uintptr)who, 0);
    prio = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (prio, err);
}

internal static uintptr libc_getpriority_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getpriority", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Getrlimit(nint which, ж<Rlimit> lim) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_getrlimit_trampoline_addr, (uintptr)which, (uintptr)lim, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_getrlimit_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getrlimit", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Getrusage(nint who, ж<Rusage> rusage) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_getrusage_trampoline_addr, (uintptr)who, (uintptr)rusage, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_getrusage_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getrusage", "/usr/lib/libSystem.B.dylib");

public static (nint sid, error err) Getsid(nint pid) {
    nint sid = default;
    error err = default;

    var (r0, _, e1) = syscall_rawSyscall(libc_getsid_trampoline_addr, (uintptr)pid, 0, 0);
    sid = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (sid, err);
}

internal static uintptr libc_getsid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getsid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Gettimeofday(ж<Timeval> tp) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_gettimeofday_trampoline_addr, (uintptr)tp, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_gettimeofday_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("gettimeofday", "/usr/lib/libSystem.B.dylib");

public static nint /*uid*/ Getuid() {
    nint uid = default;

    var (r0, _, _) = syscall_rawSyscall(libc_getuid_trampoline_addr, 0, 0, 0);
    uid = (nint)r0;
    return uid;
}

internal static uintptr libc_getuid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getuid", "/usr/lib/libSystem.B.dylib");

public static bool /*tainted*/ Issetugid() {
    bool tainted = default;

    var (r0, _, _) = syscall_rawSyscall(libc_issetugid_trampoline_addr, 0, 0, 0);
    tainted = (bool)(r0 != 0);
    return tainted;
}

internal static uintptr libc_issetugid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("issetugid", "/usr/lib/libSystem.B.dylib");

public static (nint fd, error err) Kqueue() {
    nint fd = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_kqueue_trampoline_addr, 0, 0, 0);
    fd = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (fd, err);
}

internal static uintptr libc_kqueue_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("kqueue", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Lchown(@string path, nint uid, nint gid) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_lchown_trampoline_addr, (uintptr)_p0, (uintptr)uid, (uintptr)gid);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_lchown_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("lchown", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Link(@string path, @string link) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(link);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_link_trampoline_addr, (uintptr)_p0, (uintptr)_p1, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_link_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("link", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Linkat(nint pathfd, @string path, nint linkfd, @string link, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(link);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_linkat_trampoline_addr, (uintptr)pathfd, (uintptr)_p0, (uintptr)linkfd, (uintptr)_p1, (uintptr)flags, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_linkat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("linkat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Listen(nint s, nint backlog) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_listen_trampoline_addr, (uintptr)s, (uintptr)backlog, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_listen_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("listen", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mkdir(@string path, uint32 mode) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_mkdir_trampoline_addr, (uintptr)_p0, (uintptr)mode, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mkdir_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mkdir", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mkdirat(nint dirfd, @string path, uint32 mode) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_mkdirat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)mode);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mkdirat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mkdirat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mkfifo(@string path, uint32 mode) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_mkfifo_trampoline_addr, (uintptr)_p0, (uintptr)mode, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mkfifo_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mkfifo", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mknod(@string path, uint32 mode, nint dev) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_mknod_trampoline_addr, (uintptr)_p0, (uintptr)mode, (uintptr)dev);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mknod_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mknod", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Mount(@string fsType, @string dir, nint flags, @unsafe.Pointer data) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(fsType);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(dir);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_mount_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)flags, (uintptr)data, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_mount_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mount", "/usr/lib/libSystem.B.dylib");

public static (nint fd, error err) Open(@string path, nint mode, uint32 perm) {
    nint fd = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return (fd, err);
    }
    var (r0, _, e1) = syscall_syscall(libc_open_trampoline_addr, (uintptr)_p0, (uintptr)mode, (uintptr)perm);
    fd = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (fd, err);
}

internal static uintptr libc_open_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("open", "/usr/lib/libSystem.B.dylib");

public static (nint fd, error err) Openat(nint dirfd, @string path, nint mode, uint32 perm) {
    nint fd = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return (fd, err);
    }
    var (r0, _, e1) = syscall_syscall6(libc_openat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)mode, (uintptr)perm, 0, 0);
    fd = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (fd, err);
}

internal static uintptr libc_openat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("openat", "/usr/lib/libSystem.B.dylib");

public static (nint val, error err) Pathconf(@string path, nint name) {
    nint val = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return (val, err);
    }
    var (r0, _, e1) = syscall_syscall(libc_pathconf_trampoline_addr, (uintptr)_p0, (uintptr)name, 0);
    val = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (val, err);
}

internal static uintptr libc_pathconf_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("pathconf", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) pread(nint fd, slice<byte> p, int64 offset) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(p) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(p, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall6(libc_pread_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(p), (uintptr)offset, 0, 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_pread_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("pread", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) pwrite(nint fd, slice<byte> p, int64 offset) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(p) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(p, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall6(libc_pwrite_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(p), (uintptr)offset, 0, 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_pwrite_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("pwrite", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) read(nint fd, slice<byte> p) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(p) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(p, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall(libc_read_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(p));
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_read_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("read", "/usr/lib/libSystem.B.dylib");

public static (nint n, error err) Readlink(@string path, slice<byte> buf) {
    nint n = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return (n, err);
    }
    @unsafe.Pointer _p1 = default;
    if (len(buf) > 0) {
        _p1 = @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0));
    } else {
        _p1 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall(libc_readlink_trampoline_addr, (uintptr)_p0, (uintptr)_p1, (uintptr)len(buf));
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_readlink_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("readlink", "/usr/lib/libSystem.B.dylib");

public static (nint n, error err) Readlinkat(nint dirfd, @string path, slice<byte> buf) {
    nint n = default;
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return (n, err);
    }
    @unsafe.Pointer _p1 = default;
    if (len(buf) > 0) {
        _p1 = @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0));
    } else {
        _p1 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall6(libc_readlinkat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)_p1, (uintptr)len(buf), 0, 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_readlinkat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("readlinkat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Rename(@string from, @string to) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(from);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(to);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_rename_trampoline_addr, (uintptr)_p0, (uintptr)_p1, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_rename_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("rename", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Renameat(nint fromfd, @string from, nint tofd, @string to) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(from);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(to);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_renameat_trampoline_addr, (uintptr)fromfd, (uintptr)_p0, (uintptr)tofd, (uintptr)_p1, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_renameat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("renameat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Revoke(@string path) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_revoke_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_revoke_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("revoke", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Rmdir(@string path) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_rmdir_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_rmdir_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("rmdir", "/usr/lib/libSystem.B.dylib");

public static (int64 newoffset, error err) Seek(nint fd, int64 offset, nint whence) {
    int64 newoffset = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_lseek_trampoline_addr, (uintptr)fd, (uintptr)offset, (uintptr)whence);
    newoffset = (int64)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (newoffset, err);
}

internal static uintptr libc_lseek_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("lseek", "/usr/lib/libSystem.B.dylib");

public static (nint n, error err) Select(nint nfd, ж<FdSet> r, ж<FdSet> w, ж<FdSet> e, ж<Timeval> timeout) {
    nint n = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall6(libc_select_trampoline_addr, (uintptr)nfd, (uintptr)r, (uintptr)w, (uintptr)e, (uintptr)timeout, 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_select_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("select", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setattrlist(@string path, ж<Attrlist> attrlist, slice<byte> attrBuf, nint options) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    @unsafe.Pointer _p1 = default;
    if (len(attrBuf) > 0) {
        _p1 = @unsafe.Pointer.FromPinnedBox(Ꮡ(attrBuf, 0));
    } else {
        _p1 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (_, _, e1) = syscall_syscall6(libc_setattrlist_trampoline_addr, (uintptr)_p0, (uintptr)attrlist, (uintptr)_p1, (uintptr)len(attrBuf), (uintptr)options, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setattrlist_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setattrlist", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setegid(nint egid) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_setegid_trampoline_addr, (uintptr)egid, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setegid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setegid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Seteuid(nint euid) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_seteuid_trampoline_addr, (uintptr)euid, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_seteuid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("seteuid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setgid(nint gid) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_setgid_trampoline_addr, (uintptr)gid, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setgid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setgid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setlogin(@string name) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(name);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_setlogin_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setlogin_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setlogin", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setpgid(nint pid, nint pgid) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_setpgid_trampoline_addr, (uintptr)pid, (uintptr)pgid, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setpgid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setpgid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setpriority(nint which, nint who, nint prio) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_setpriority_trampoline_addr, (uintptr)which, (uintptr)who, (uintptr)prio);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setpriority_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setpriority", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setprivexec(nint flag) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_setprivexec_trampoline_addr, (uintptr)flag, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setprivexec_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setprivexec", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setregid(nint rgid, nint egid) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_setregid_trampoline_addr, (uintptr)rgid, (uintptr)egid, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setregid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setregid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setreuid(nint ruid, nint euid) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_setreuid_trampoline_addr, (uintptr)ruid, (uintptr)euid, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setreuid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setreuid", "/usr/lib/libSystem.B.dylib");

public static (nint pid, error err) Setsid() {
    nint pid = default;
    error err = default;

    var (r0, _, e1) = syscall_rawSyscall(libc_setsid_trampoline_addr, 0, 0, 0);
    pid = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (pid, err);
}

internal static uintptr libc_setsid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setsid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Settimeofday(ж<Timeval> tp) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_settimeofday_trampoline_addr, (uintptr)tp, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_settimeofday_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("settimeofday", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Setuid(nint uid) {
    error err = default;

    var (_, _, e1) = syscall_rawSyscall(libc_setuid_trampoline_addr, (uintptr)uid, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_setuid_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("setuid", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Symlink(@string path, @string link) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(link);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_symlink_trampoline_addr, (uintptr)_p0, (uintptr)_p1, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_symlink_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("symlink", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Symlinkat(@string oldpath, nint newdirfd, @string newpath) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(oldpath);
    if (err != nil) {
        return err;
    }
    ж<byte> _p1 = default;
    (_p1, err) = BytePtrFromString(newpath);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_symlinkat_trampoline_addr, (uintptr)_p0, (uintptr)newdirfd, (uintptr)_p1);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_symlinkat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("symlinkat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Sync() {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_sync_trampoline_addr, 0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_sync_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("sync", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Truncate(@string path, int64 length) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_truncate_trampoline_addr, (uintptr)_p0, (uintptr)length, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_truncate_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("truncate", "/usr/lib/libSystem.B.dylib");

public static nint /*oldmask*/ Umask(nint newmask) {
    nint oldmask = default;

    var (r0, _, _) = syscall_syscall(libc_umask_trampoline_addr, (uintptr)newmask, 0, 0);
    oldmask = (nint)r0;
    return oldmask;
}

internal static uintptr libc_umask_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("umask", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Undelete(@string path) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_undelete_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_undelete_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("undelete", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Unlink(@string path) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_unlink_trampoline_addr, (uintptr)_p0, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_unlink_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("unlink", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Unlinkat(nint dirfd, @string path, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_unlinkat_trampoline_addr, (uintptr)dirfd, (uintptr)_p0, (uintptr)flags);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_unlinkat_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("unlinkat", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Unmount(@string path, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_unmount_trampoline_addr, (uintptr)_p0, (uintptr)flags, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_unmount_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("unmount", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) write(nint fd, slice<byte> p) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(p) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(p, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall(libc_write_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(p));
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_write_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("write", "/usr/lib/libSystem.B.dylib");

internal static (uintptr ret, error err) mmap(uintptr addr, uintptr length, nint prot, nint flag, nint fd, int64 pos) {
    uintptr ret = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall6(libc_mmap_trampoline_addr, (uintptr)addr, (uintptr)length, (uintptr)prot, (uintptr)flag, (uintptr)fd, (uintptr)pos);
    ret = (uintptr)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (ret, err);
}

internal static uintptr libc_mmap_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("mmap", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ munmap(uintptr addr, uintptr length) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_munmap_trampoline_addr, (uintptr)addr, (uintptr)length, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_munmap_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("munmap", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) readv(nint fd, slice<Iovec> iovecs) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(iovecs) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(iovecs, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall(libc_readv_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(iovecs));
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_readv_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("readv", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) preadv(nint fd, slice<Iovec> iovecs, int64 offset) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(iovecs) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(iovecs, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall6(libc_preadv_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(iovecs), (uintptr)offset, 0, 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_preadv_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("preadv", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) writev(nint fd, slice<Iovec> iovecs) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(iovecs) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(iovecs, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall(libc_writev_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(iovecs));
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_writev_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("writev", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) pwritev(nint fd, slice<Iovec> iovecs, int64 offset) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(iovecs) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(iovecs, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var (r0, _, e1) = syscall_syscall6(libc_pwritev_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)len(iovecs), (uintptr)offset, 0, 0);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_pwritev_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("pwritev", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fstat(nint fd, ж<Stat_t> stat) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_fstat64_trampoline_addr, (uintptr)fd, (uintptr)stat, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fstat64_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fstat64", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fstatat(nint fd, @string path, ж<Stat_t> stat, nint flags) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall6(libc_fstatat64_trampoline_addr, (uintptr)fd, (uintptr)_p0, (uintptr)stat, (uintptr)flags, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fstatat64_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fstatat64", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Fstatfs(nint fd, ж<Statfs_t> stat) {
    error err = default;

    var (_, _, e1) = syscall_syscall(libc_fstatfs64_trampoline_addr, (uintptr)fd, (uintptr)stat, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_fstatfs64_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fstatfs64", "/usr/lib/libSystem.B.dylib");

internal static (nint n, error err) getfsstat(@unsafe.Pointer buf, uintptr size, nint flags) {
    nint n = default;
    error err = default;

    var (r0, _, e1) = syscall_syscall(libc_getfsstat64_trampoline_addr, (uintptr)buf, (uintptr)size, (uintptr)flags);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

internal static uintptr libc_getfsstat64_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("getfsstat64", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Lstat(@string path, ж<Stat_t> stat) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_lstat64_trampoline_addr, (uintptr)_p0, (uintptr)stat, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_lstat64_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("lstat64", "/usr/lib/libSystem.B.dylib");

internal static error /*err*/ ptrace1(nint request, nint pid, uintptr addr, uintptr data) {
    error err = default;

    var (_, _, e1) = syscall_syscall6(libc_ptrace_trampoline_addr, (uintptr)request, (uintptr)pid, (uintptr)addr, (uintptr)data, 0, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_ptrace_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("ptrace", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Stat(@string path, ж<Stat_t> stat) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_stat64_trampoline_addr, (uintptr)_p0, (uintptr)stat, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_stat64_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("stat64", "/usr/lib/libSystem.B.dylib");

public static error /*err*/ Statfs(@string path, ж<Statfs_t> stat) {
    error err = default;

    ж<byte> _p0 = default;
    (_p0, err) = BytePtrFromString(path);
    if (err != nil) {
        return err;
    }
    var (_, _, e1) = syscall_syscall(libc_statfs64_trampoline_addr, (uintptr)_p0, (uintptr)stat, 0);
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return err;
}

internal static uintptr libc_statfs64_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("statfs64", "/usr/lib/libSystem.B.dylib");

} // end unix_package
