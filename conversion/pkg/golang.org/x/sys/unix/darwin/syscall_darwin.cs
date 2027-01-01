// Copyright 2009,2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using fmt = fmt_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using ꓸꓸꓸnint = variadic<nint>;

partial class unix_package {

internal static (uintptr dir, error err) fdopendir(nint fd) {
    uintptr dir = default;
    error err = default;

    var (r0, _, e1) = syscall_syscallPtr(libc_fdopendir_trampoline_addr, (uintptr)fd, 0, 0);
    dir = (uintptr)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (dir, err);
}

internal static uintptr libc_fdopendir_trampoline_addr = (uintptr)global::go.GoCgoDynamicImports.ResolveOrZero("fdopendir", "/usr/lib/libSystem.B.dylib");

public static (nint n, error err) Getdirentries(nint fd, slice<byte> buf, ж<uintptr> basep) { nint n = default; error err = default; GoFrame ᒐ = default; try {
    (var skip, err) = Seek(fd, 0, 1);
    if (err != nil) {
        (n, err) = (0, err); goto ᒐdone;
    }

    (var fd2, err) = Openat(fd, ".", O_RDONLY, 0);
    if (err != nil) {
        (n, err) = (0, err); goto ᒐdone;
    }
    (var d, err) = fdopendir(fd2);
    if (err != nil) {
        Close(fd2);
        (n, err) = (0, err); goto ᒐdone;
    }
    defer(closedir, d, ref ᒐ);

    int64 cnt = default;
    for (;;) {
        ref var entry = ref heap(new Dirent(), out var Ꮡentry);
        ref var entryp = ref heap<ж<Dirent>>(out var Ꮡentryp);
        var e = readdir_r(d, Ꮡentry, Ꮡentryp);
        if (e != 0) {
            (n, err) = (n, errnoErr(e)); goto ᒐdone;
        }
        if (entryp == nil) {
            break;
        }
        if (skip > 0) {
            skip--;
            cnt++;
            continue;
        }

        nint reclen = (nint)entry.Reclen;
        if (reclen > len(buf)) {
            break;
        }

        var s = @unsafe.Slice(Ꮡentry.Reinterpret<Dirent, byte>(), reclen);
        copy(buf, s);

        buf = buf.slice(reclen);
        n += reclen;
        cnt++;
    }
    (_, err) = Seek(fd, cnt, 0);
    if (err != nil) {
        goto ᒐdone;
    }

    (n, err) = (n, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (n, err); }

partial struct SockaddrDatalink {
    public uint8 Len;
    public uint8 Family;
    public uint16 Index;
    public uint8 Type;
    public uint8 Nlen;
    public uint8 Alen;
    public uint8 Slen;
    public array<int8> Data = new(12);
    internal RawSockaddrDatalink raw;
}

partial struct SockaddrCtl {
    public uint32 ID;
    public uint32 Unit;
    internal RawSockaddrCtl raw;
}

internal static (@unsafe.Pointer, _Socklen, error) sockaddr⁔(/*this*/ ж<SockaddrCtl> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    sa.raw.Sc_len = SizeofSockaddrCtl;
    sa.raw.Sc_family = AF_SYSTEM;
    sa.raw.Ss_sysaddr = AF_SYS_CONTROL;
    sa.raw.Sc_id = sa.ID;
    sa.raw.Sc_unit = sa.Unit;
    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), SizeofSockaddrCtl, default);
}

partial struct SockaddrVM {
    public uint32 CID;
    public uint32 Port;
    internal RawSockaddrVM raw;
}

internal static (@unsafe.Pointer, _Socklen, error) sockaddr⁔(/*this*/ ж<SockaddrVM> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    sa.raw.Len = SizeofSockaddrVM;
    sa.raw.Family = AF_VSOCK;
    sa.raw.Port = sa.Port;
    sa.raw.Cid = sa.CID;

    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), SizeofSockaddrVM, default);
}

internal static (Sockaddr, error) anyToSockaddrGOOS(nint fd, ж<RawSockaddrAny> Ꮡrsa) {
    ref var rsa = ref Ꮡrsa.DerefOrNull();

    switch (rsa.Addr.Family) {
    case var ᴛ when ᴛ == AF_SYSTEM: {
        var pp = Ꮡrsa.Reinterpret<RawSockaddrAny, RawSockaddrCtl>();
        if (pp.Ss_sysaddr == AF_SYS_CONTROL) {
            var sa = @new<SockaddrCtl>();
            sa.ID = pp.Sc_id;
            sa.Unit = pp.Sc_unit;
            return (new SockaddrCtlжSockaddr(sa), default);
        }
        break;
    }
    case var ᴛ when ᴛ == AF_VSOCK: {
        var pp = Ꮡrsa.Reinterpret<RawSockaddrAny, RawSockaddrVM>();
        var sa = Ꮡ(new SockaddrVM(
            CID: pp.Cid,
            Port: pp.Port
        ));
        return (new SockaddrVMжSockaddr(sa), default);
    }}

    return (default, EAFNOSUPPORT);
}

public static UntypedInt SYS___SYSCTL => /* SYS_SYSCTL */ 202;

internal static (slice<_C_int> mib, error err) nametomib(@string name) {
    slice<_C_int> mib = default;
    error err = default;

    uintptr siz = /* unsafe.Sizeof(mib[0]) */ 4;

    ref var buf = ref heap(new array<_C_int>(14), out var Ꮡbuf);
    ref var n = ref heap<uintptr>((uintptr)CTL_MAXNAME * siz, out var Ꮡn);

    var p = Ꮡbuf.at<_C_int>(0).Reinterpret<_C_int, byte>();
    (var bytes, err) = ByteSliceFromString(name);
    if (err != nil) {
        return (default, err);
    }

    err = sysctl([0, 3], p, Ꮡn, Ꮡ(bytes, 0), (uintptr)len(name)); if (err != nil) {
        return (default, err);
    }
    return (buf.slice(0, n / siz), default);
}

internal static (uint64, bool) direntIno(slice<byte> buf) {
    return readInt(buf, /* unsafe.Offsetof(Dirent{}.Ino) */ (uintptr)0, /* unsafe.Sizeof(Dirent{}.Ino) */ (uintptr)8);
}

internal static (uint64, bool) direntReclen(slice<byte> buf) {
    return readInt(buf, /* unsafe.Offsetof(Dirent{}.Reclen) */ (uintptr)16, /* unsafe.Sizeof(Dirent{}.Reclen) */ (uintptr)2);
}

internal static (uint64, bool) direntNamlen(slice<byte> buf) {
    return readInt(buf, /* unsafe.Offsetof(Dirent{}.Namlen) */ (uintptr)18, /* unsafe.Sizeof(Dirent{}.Namlen) */ (uintptr)2);
}

public static error /*err*/ PtraceAttach(nint pid) { return ptrace(PT_ATTACH, pid, 0, 0); }
public static error /*err*/ PtraceDetach(nint pid) { return ptrace(PT_DETACH, pid, 0, 0); }
public static error /*err*/ PtraceDenyAttach() { return ptrace(PT_DENY_ATTACH, 0, 0, 0); }

public static error /*err*/ Pipe(slice<nint> p) {
    error err = default;

    if (len(p) != 2) {
        return EINVAL;
    }
    ref var x = ref heap(new array<int32>(2), out var Ꮡx);
    err = pipe(Ꮡx);
    if (err == nil) {
        p[0] = (nint)x[0];
        p[1] = (nint)x[1];
    }
    return err;
}

public static (nint n, error err) Getfsstat(slice<Statfs_t> buf, nint flags) {
    @unsafe.Pointer _p0 = default;
    uintptr bufsize = default;
    if (len(buf) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0));
        bufsize = /* unsafe.Sizeof(Statfs_t{}) */ (uintptr)2168 * (uintptr)len(buf);
    }
    return getfsstat(_p0, bufsize, flags);
}

internal static ж<byte> xattrPointer(slice<byte> dest) {
    ж<byte> destp = default;
    if (len(dest) > 0) {
        destp = Ꮡ(dest, 0);
    }
    return destp;
}

public static (nint sz, error err) Getxattr(@string path, @string attr, slice<byte> dest) {
    return getxattr(path, attr, xattrPointer(dest), len(dest), 0, 0);
}

public static (nint sz, error err) Lgetxattr(@string link, @string attr, slice<byte> dest) {
    return getxattr(link, attr, xattrPointer(dest), len(dest), 0, XATTR_NOFOLLOW);
}

public static (nint sz, error err) Fgetxattr(nint fd, @string attr, slice<byte> dest) {
    return fgetxattr(fd, attr, xattrPointer(dest), len(dest), 0, 0);
}

public static error /*err*/ Setxattr(@string path, @string attr, slice<byte> data, nint flags) {
    return setxattr(path, attr, xattrPointer(data), len(data), 0, flags);
}

public static error /*err*/ Lsetxattr(@string link, @string attr, slice<byte> data, nint flags) {
    return setxattr(link, attr, xattrPointer(data), len(data), 0, flags | (nint)XATTR_NOFOLLOW);
}

public static error /*err*/ Fsetxattr(nint fd, @string attr, slice<byte> data, nint flags) {
    return fsetxattr(fd, attr, xattrPointer(data), len(data), 0, 0);
}

public static error /*err*/ Removexattr(@string path, @string attr) {
    return removexattr(path, attr, 0);
}

public static error /*err*/ Lremovexattr(@string link, @string attr) {
    return removexattr(link, attr, XATTR_NOFOLLOW);
}

public static error /*err*/ Fremovexattr(nint fd, @string attr) {
    return fremovexattr(fd, attr, 0);
}

public static (nint sz, error err) Listxattr(@string path, slice<byte> dest) {
    return listxattr(path, xattrPointer(dest), len(dest), 0);
}

public static (nint sz, error err) Llistxattr(@string link, slice<byte> dest) {
    return listxattr(link, xattrPointer(dest), len(dest), XATTR_NOFOLLOW);
}

public static (nint sz, error err) Flistxattr(nint fd, slice<byte> dest) {
    return flistxattr(fd, xattrPointer(dest), len(dest), 0);
}

public static error /*err*/ Kill(nint pid, syscall.Signal signum) { return kill(pid, (nint)signum, 1); }

public static error IoctlCtlInfo(nint fd, ж<CtlInfo> ctlInfo) {
    return ioctlPtr(fd, CTLIOCGINFO, @unsafe.Pointer.FromPinnedBox(ctlInfo));
}

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct IfreqMTU {
    [FieldOffset(0)] public array16<byte> Name;
    [FieldOffset(16)] public int32 MTU;
}

public static (ж<IfreqMTU>, error) IoctlGetIfreqMTU(nint fd, @string ifname) {
    ref var ifreq = ref heap(new IfreqMTU(), out var Ꮡifreq);
    copy(Ꮡifreq.ᏑName.ΔInlineSlice<byte>()[..], ifname);
    var err = ioctlPtr(fd, SIOCGIFMTU, @unsafe.Pointer.FromPinnedBox(Ꮡifreq));
    return (Ꮡifreq, err);
}

public static error IoctlSetIfreqMTU(nint fd, ж<IfreqMTU> ifreq) {
    return ioctlPtr(fd, SIOCSIFMTU, @unsafe.Pointer.FromPinnedBox(ifreq));
}

public static error /*err*/ RenamexNp(@string from, @string to, uint32 flag) {
    return renamexNp(from, to, flag);
}

public static error /*err*/ RenameatxNp(nint fromfd, @string from, nint tofd, @string to, uint32 flag) {
    return renameatxNp(fromfd, from, tofd, to, flag);
}

public static error Uname(ж<Utsname> Ꮡuname) {
    ref var uname = ref Ꮡuname.DerefOrNull();

    var mib = slice<_C_int>([CTL_KERN, KERN_OSTYPE]);
    ref var n = ref heap<uintptr>(/* unsafe.Sizeof(uname.Sysname) */ (uintptr)256, out var Ꮡn);
    {
        var err = sysctl(mib, Ꮡuname.at(Utsname.ᏑSysname, 0), Ꮡn, nil, 0); if (err != nil) {
            return err;
        }
    }

    mib = [CTL_KERN, KERN_HOSTNAME];
    n = /* unsafe.Sizeof(uname.Nodename) */ (uintptr)256;
    {
        var err = sysctl(mib, Ꮡuname.at(Utsname.ᏑNodename, 0), Ꮡn, nil, 0); if (err != nil) {
            return err;
        }
    }

    mib = [CTL_KERN, KERN_OSRELEASE];
    n = /* unsafe.Sizeof(uname.Release) */ (uintptr)256;
    {
        var err = sysctl(mib, Ꮡuname.at(Utsname.ᏑRelease, 0), Ꮡn, nil, 0); if (err != nil) {
            return err;
        }
    }

    mib = [CTL_KERN, KERN_VERSION];
    n = /* unsafe.Sizeof(uname.Version) */ (uintptr)256;
    {
        var err = sysctl(mib, Ꮡuname.at(Utsname.ᏑVersion, 0), Ꮡn, nil, 0); if (err != nil) {
            return err;
        }
    }

    foreach (var (i, b) in range(uname.Version.ΔRangeSnapshot())) {
        if (b == '\n' || b == '\t') {
            if (i == /* len(uname.Version) */ 256 - 1) {
                uname.Version[i] = 0;
            } else {
                uname.Version[i] = (byte)' ';
            }
        }
    }

    mib = [CTL_HW, HW_MACHINE];
    n = /* unsafe.Sizeof(uname.Machine) */ (uintptr)256;
    {
        var err = sysctl(mib, Ꮡuname.at(Utsname.ᏑMachine, 0), Ꮡn, nil, 0); if (err != nil) {
            return err;
        }
    }

    return default;
}

public static (nint written, error err) Sendfile(nint outfd, nint infd, ж<int64> Ꮡoffset, nint count) {
    nint written = default;
    error err = default;
    ref var offset = ref Ꮡoffset.DerefOrNull();

    if (raceenabled) {
        raceReleaseMerge(@unsafe.Pointer.FromPinnedBox(ᏑioSync));
    }
    ref var length = ref heap(new int64(), out var Ꮡlength);

    length = (int64)count;
    err = sendfile(infd, outfd, offset, Ꮡlength, nil, 0);
    written = (nint)length;
    return (written, err);
}

public static (ж<IPMreqn>, error) GetsockoptIPMreqn(nint fd, nint level, nint opt) {
    ref var value = ref heap(new IPMreqn(), out var Ꮡvalue);
    ref var vallen = ref heap<_Socklen>((_Socklen)SizeofIPMreqn, out var Ꮡvallen);
    var errno = getsockopt(fd, level, opt, @unsafe.Pointer.FromPinnedBox(Ꮡvalue), Ꮡvallen);
    return (Ꮡvalue, errno);
}

public static error /*err*/ SetsockoptIPMreqn(nint fd, nint level, nint opt, ж<IPMreqn> mreq) {
    return setsockopt(fd, level, opt, @unsafe.Pointer.FromPinnedBox(mreq), /* unsafe.Sizeof(*mreq) */ (uintptr)12);
}

public static (ж<Xucred>, error) GetsockoptXucred(nint fd, nint level, nint opt) {
    var x = @new<Xucred>();
    ref var vallen = ref heap<_Socklen>((_Socklen)SizeofXucred, out var Ꮡvallen);
    var err = getsockopt(fd, level, opt, @unsafe.Pointer.FromPinnedBox(x), Ꮡvallen);
    return (x, err);
}

public static (ж<TCPConnectionInfo>, error) GetsockoptTCPConnectionInfo(nint fd, nint level, nint opt) {
    ref var value = ref heap(new TCPConnectionInfo(), out var Ꮡvalue);
    ref var vallen = ref heap<_Socklen>((_Socklen)SizeofTCPConnectionInfo, out var Ꮡvallen);
    var err = getsockopt(fd, level, opt, @unsafe.Pointer.FromPinnedBox(Ꮡvalue), Ꮡvallen);
    return (Ꮡvalue, err);
}

public static (ж<KinfoProc>, error) SysctlKinfoProc(@string name, params ꓸꓸꓸnint argsʗp) {
    var args = argsʗp;

    var (mib, err) = sysctlmib(name, args.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }

    ref var kinfo = ref heap(new KinfoProc(), out var Ꮡkinfo);
    ref var n = ref heap<uintptr>((uintptr)SizeofKinfoProc, out var Ꮡn);
    var errΔ1 = sysctl(mib, Ꮡkinfo.Reinterpret<KinfoProc, byte>(), Ꮡn, nil, 0); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    if (n != SizeofKinfoProc) {
        return (default, EIO);
    }
    return (Ꮡkinfo, default);
}

public static (slice<KinfoProc>, error) SysctlKinfoProcSlice(@string name, params ꓸꓸꓸnint argsʗp) {
    var args = argsʗp;

    var (mib, err) = sysctlmib(name, args.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }

    for (;;) {
        ref var n = ref heap<uintptr>((uintptr)0, out var Ꮡn);
        var errΔ1 = sysctl(mib, nil, Ꮡn, nil, 0); if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        if (n == 0) {
            return (default, default);
        }
        if (n % (uintptr)SizeofKinfoProc != 0) {
            return (default, fmt.Errorf("sysctl() returned a size of %d, which is not a multiple of %d"u8, n, (nint)(SizeofKinfoProc)));
        }

        var buf = new slice<KinfoProc>((nint)(n / (uintptr)SizeofKinfoProc), () => new());
        var errΔ2 = sysctl(mib, Ꮡ(buf, 0).Reinterpret<KinfoProc, byte>(), Ꮡn, nil, 0); if (errΔ2 != nil) {
            if (AreEqual(errΔ2, ENOMEM)) {
                continue;
            }
            return (default, errΔ2);
        }
        if (n % (uintptr)SizeofKinfoProc != 0) {
            return (default, fmt.Errorf("sysctl() returned a size of %d, which is not a multiple of %d"u8, n, (nint)(SizeofKinfoProc)));
        }

        return (buf.slice(0, n / (uintptr)SizeofKinfoProc), default);
    }
}

public static error /*err*/ PthreadChdir(@string path) {
    return pthread_chdir_np(path);
}

public static error /*err*/ PthreadFchdir(nint fd) {
    return pthread_fchdir_np(fd);
}

public static partial (uintptr n, error err) Connectx(nint fd, uint32 srcIf, Sockaddr srcAddr, Sockaddr dstAddr, SaeAssocID associd, uint32 flags, slice<Iovec> iov, ж<SaeConnID> connid) {
    ref var n = ref heap(new uintptr(), out var Ꮡn);
    error err = default;

    ref var endpoints = ref heap<SaEndpoints>(new SaEndpoints(
        Srcif: srcIf
    ), out var Ꮡendpoints);

    if (srcAddr != nil) {
        var (addrp, addrlen, errΔ1) = srcAddr.sockaddr();
        if (errΔ1 != nil) {
            return (n = 0, errΔ1);
        }
        endpoints.Srcaddr = @unsafe.Pointer.To<RawSockaddr>(addrp);
        endpoints.Srcaddrlen = (uint32)addrlen;
    }

    if (dstAddr != nil) {
        var (addrp, addrlen, errΔ2) = dstAddr.sockaddr();
        if (errΔ2 != nil) {
            return (n = 0, errΔ2);
        }
        endpoints.Dstaddr = @unsafe.Pointer.To<RawSockaddr>(addrp);
        endpoints.Dstaddrlen = (uint32)addrlen;
    }

    err = connectx(fd, Ꮡendpoints, associd, flags, iov, Ꮡn, connid);
    return (n, err);
}

} // end unix_package
