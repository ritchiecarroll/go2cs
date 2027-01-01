// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using @unsafe = unsafe_package;

partial class unix_package {

public static (nint n, error err) Select(nint nfd, ж<FdSet> r, ж<FdSet> w, ж<FdSet> e, ж<Timeval> Ꮡtimeout) {
    ref var timeout = ref Ꮡtimeout.DerefOrNull();

    ж<Timespec> ts = default;
    if (Ꮡtimeout != nil) {
        ts = Ꮡ(new Timespec(Sec: timeout.Sec, Nsec: timeout.Usec * 1000));
    }
    return pselect6(nfd, r, w, e, ts, nil);
}

public static error /*err*/ Stat(@string path, ж<Stat_t> stat) {
    return Fstatat(AT_FDCWD, path, stat, 0);
}

public static error /*err*/ Lchown(@string path, nint uid, nint gid) {
    return Fchownat(AT_FDCWD, path, uid, gid, AT_SYMLINK_NOFOLLOW);
}

public static error /*err*/ Lstat(@string path, ж<Stat_t> stat) {
    return Fstatat(AT_FDCWD, path, stat, AT_SYMLINK_NOFOLLOW);
}

public static error /*err*/ Ustat(nint dev, ж<Ustat_t> ubuf) {
    return ENOSYS;
}

internal static Timespec setTimespec(int64 sec, int64 nsec) {
    return new Timespec(Sec: sec, Nsec: nsec);
}

internal static Timeval setTimeval(int64 sec, int64 usec) {
    return new Timeval(Sec: sec, Usec: usec);
}

internal static error /*err*/ futimesat(nint dirfd, @string path, /*[2]*/ ж<array<Timeval>> tv) {
    if (tv == nil) {
        return utimensat(dirfd, path, ж<array<Timespec>>.NilBoxOfDims(2L), 0);
    }

    var ts = slice<Timespec>([
        NsecToTimespec(TimevalToNsec(tv.ElementRef(0))),
        NsecToTimespec(TimevalToNsec(tv.ElementRef(1)))
    ]);
    return utimensat(dirfd, path, array<Timespec>.AliasPointer(Ꮡ(ts, 0), 2), 0);
}

public static (Time_t, error) Time(ж<Time_t> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    ref var tv = ref heap(new Timeval(), out var Ꮡtv);
    var err = Gettimeofday(Ꮡtv);
    if (err != nil) {
        return (0, err);
    }
    if (Ꮡt != nil) {
        t = (Time_t)tv.Sec;
    }
    return ((Time_t)tv.Sec, default);
}

public static error Utime(@string path, ж<Utimbuf> Ꮡbuf) {
    ref var buf = ref Ꮡbuf.DerefOrNull();

    if (Ꮡbuf == nil) {
        return Utimes(path, default);
    }
    var tv = slice<Timeval>([
        new(Sec: buf.Actime),
        new(Sec: buf.Modtime)
    ]);
    return Utimes(path, tv);
}

internal static error /*err*/ utimes(@string path, /*[2]*/ ж<array<Timeval>> tv) {
    if (tv == nil) {
        return utimensat(AT_FDCWD, path, ж<array<Timespec>>.NilBoxOfDims(2L), 0);
    }

    var ts = slice<Timespec>([
        NsecToTimespec(TimevalToNsec(tv.ElementRef(0))),
        NsecToTimespec(TimevalToNsec(tv.ElementRef(1)))
    ]);
    return utimensat(AT_FDCWD, path, array<Timespec>.AliasPointer(Ꮡ(ts, 0), 2), 0);
}

public static error Getrlimit(nint resource, ж<Rlimit> rlim) {
    var err = Prlimit(0, resource, nil, rlim);
    if (!AreEqual(err, ENOSYS)) {
        return err;
    }
    return getrlimit(resource, rlim);
}

internal static uint64 PC⁔(/*this*/ ref PtraceRegs r) { return r.Pc; }

internal static void SetPC⁔(/*this*/ ref PtraceRegs r, uint64 pc) { r.Pc = pc; }

internal static void SetLen⁔(/*this*/ ref Iovec iov, nint length) {
    iov.Len = (uint64)length;
}

internal static void SetControllen⁔(/*this*/ ref Msghdr msghdr, nint length) {
    msghdr.Controllen = (uint64)length;
}

internal static void SetIovlen⁔(/*this*/ ref Msghdr msghdr, nint length) {
    msghdr.Iovlen = (uint64)length;
}

internal static void SetLen⁔(/*this*/ ref Cmsghdr cmsg, nint length) {
    cmsg.Len = (uint64)length;
}

internal static void SetServiceNameLen⁔(/*this*/ ref RawSockaddrNFCLLCP rsa, nint length) {
    rsa.Service_name_len = (uint64)length;
}

public static error Pause() {
    var (_, err) = ppoll(nil, 0, nil, nil);
    return err;
}

public static error KexecFileLoad(nint kernelFd, nint initrdFd, @string cmdline, nint flags) {
    nint cmdlineLen = len(cmdline);
    if (cmdlineLen > 0) {
        cmdlineLen++;
    }
    return kexecFileLoad(kernelFd, initrdFd, cmdlineLen, cmdline, flags);
}

public static UntypedInt SYS_FSTATAT => /* SYS_NEWFSTATAT */ 79;

} // end unix_package
