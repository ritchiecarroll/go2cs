// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using runtime = runtime_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class unix_package {

public const bool ImplementsGetwd = true;

public static (@string, error) Getwd() {
    array<byte> buf = new(1024); /* PathMax */
    var (_, err) = Getcwd(buf[0..]);
    if (err != nil) {
        return ("", err);
    }
    nint n = clen(buf[..]);
    if (n < 1) {
        return ("", EINVAL);
    }
    return ((@string)(buf.slice(0, n)), default);
}

public static (slice<nint> gids, error err) Getgroups() {
    slice<nint> gids = default;
    error err = default;

    (var n, err) = getgroups(0, nil);
    if (err != nil) {
        return (default, err);
    }
    if (n == 0) {
        return (default, default);
    }

    if (n < 0 || n > 1000) {
        return (default, EINVAL);
    }

    var a = new slice<_Gid_t>(n);
    (n, err) = getgroups(n, Ꮡ(a, 0));
    if (err != nil) {
        return (default, err);
    }
    gids = new slice<nint>(n);
    foreach (var (i, v) in range(a.slice(0, n))) {
        gids[i] = (nint)v;
    }
    return (gids, err);
}

public static error /*err*/ Setgroups(slice<nint> gids) {
    if (len(gids) == 0) {
        return setgroups(0, nil);
    }

    var a = new slice<_Gid_t>(len(gids));
    foreach (var (i, v) in range(gids)) {
        a[i] = (_Gid_t)(uint32)v;
    }
    return setgroups(len(a), Ꮡ(a, 0));
}

partial struct WaitStatus /*num:uint32*/;

internal static UntypedInt mask => 0x7F;
internal static UntypedInt core => 0x80;
internal static UntypedInt shift => 8;
internal static UntypedInt exited => 0;
internal static UntypedInt killed => 9;
internal static UntypedInt stopped => 0x7F;

internal static bool Exited⁔(/*this*/ WaitStatus w) { return (WaitStatus)(w & (uint32)mask) == exited; }

internal static nint ExitStatus⁔(/*this*/ WaitStatus w) {
    if ((WaitStatus)(w & (uint32)mask) != exited) {
        return -1;
    }
    return (nint)(w >> (int)(shift));
}

internal static bool Signaled⁔(/*this*/ WaitStatus w) { return (WaitStatus)(w & (uint32)mask) != stopped && (WaitStatus)(w & (uint32)mask) != 0; }

internal static syscall.Signal Signal⁔(/*this*/ WaitStatus w) {
    syscall.Signal sig = (syscall.Signal)(nint)((WaitStatus)(w & (uint32)mask));
    if (sig == stopped || sig == 0) {
        return -1;
    }
    return sig;
}

internal static bool CoreDump⁔(/*this*/ WaitStatus w) { return w.Signaled() && (WaitStatus)(w & (uint32)core) != 0; }

internal static bool Stopped⁔(/*this*/ WaitStatus w) { return (WaitStatus)(w & (uint32)mask) == stopped && ((syscall.Signal)(nint)((w >> (int)(shift)))) != SIGSTOP; }

internal static bool Killed⁔(/*this*/ WaitStatus w) { return (WaitStatus)(w & (uint32)mask) == killed && ((syscall.Signal)(nint)((w >> (int)(shift)))) != SIGKILL; }

internal static bool Continued⁔(/*this*/ WaitStatus w) { return (WaitStatus)(w & (uint32)mask) == stopped && ((syscall.Signal)(nint)((w >> (int)(shift)))) == SIGSTOP; }

internal static syscall.Signal StopSignal⁔(/*this*/ WaitStatus w) {
    if (!w.Stopped()) {
        return -1;
    }
    return (syscall.Signal)(((syscall.Signal)(nint)((w >> (int)(shift)))) & 0xFF);
}

internal static nint TrapCause⁔(/*this*/ WaitStatus w) { return -1; }

public static (nint wpid, error err) Wait4(nint pid, ж<WaitStatus> Ꮡwstatus, nint options, ж<Rusage> rusage) {
    nint wpid = default;
    error err = default;
    ref var wstatus = ref Ꮡwstatus.DerefOrNull();

    ref var status = ref heap(new _C_int(), out var Ꮡstatus);
    (wpid, err) = wait4(pid, Ꮡstatus, options, rusage);
    if (Ꮡwstatus != nil) {
        wstatus = (WaitStatus)(uint32)status;
    }
    return (wpid, err);
}

internal static (@unsafe.Pointer, _Socklen, error) sockaddr⁔(/*this*/ ж<SockaddrInet4> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    if (sa.Port < 0 || sa.Port > 0xFFFF) {
        return (default, 0, EINVAL);
    }
    sa.raw.Len = SizeofSockaddrInet4;
    sa.raw.Family = AF_INET;
    var p = @unsafe.ArrayPointer<byte>.Of(Ꮡsa.Ꮡraw.ᏑPort, 2);
    p.ElementRef(0) = (byte)(sa.Port >> 8);
    p.ElementRef(1) = (byte)sa.Port;
    sa.raw.Addr = sa.Addr;
    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), (_Socklen)(uint32)sa.raw.Len, default);
}

internal static (@unsafe.Pointer, _Socklen, error) sockaddr⁔(/*this*/ ж<SockaddrInet6> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    if (sa.Port < 0 || sa.Port > 0xFFFF) {
        return (default, 0, EINVAL);
    }
    sa.raw.Len = SizeofSockaddrInet6;
    sa.raw.Family = AF_INET6;
    var p = @unsafe.ArrayPointer<byte>.Of(Ꮡsa.Ꮡraw.ᏑPort, 2);
    p.ElementRef(0) = (byte)(sa.Port >> 8);
    p.ElementRef(1) = (byte)sa.Port;
    sa.raw.Scope_id = sa.ZoneId;
    sa.raw.Addr = sa.Addr;
    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), (_Socklen)(uint32)sa.raw.Len, default);
}

internal static (@unsafe.Pointer, _Socklen, error) sockaddr⁔(/*this*/ ж<SockaddrUnix> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    @string name = sa.Name;
    nint n = len(name);
    if (n >= /* len(sa.raw.Path) */ 104 || n == 0) {
        return (default, 0, EINVAL);
    }
    sa.raw.Len = (byte)(3 + n);
    sa.raw.Family = AF_UNIX;
    foreach (var i in range(n)) {
        sa.raw.Path[i] = (int8)name[i];
    }
    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), (_Socklen)(uint32)sa.raw.Len, default);
}

internal static (@unsafe.Pointer, _Socklen, error) sockaddr⁔(/*this*/ ж<SockaddrDatalink> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    if (sa.Index == 0) {
        return (default, 0, EINVAL);
    }
    sa.raw.Len = sa.Len;
    sa.raw.Family = AF_LINK;
    sa.raw.Index = sa.Index;
    sa.raw.Type = sa.Type;
    sa.raw.Nlen = sa.Nlen;
    sa.raw.Alen = sa.Alen;
    sa.raw.Slen = sa.Slen;
    sa.raw.Data = sa.Data;
    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), SizeofSockaddrDatalink, default);
}

internal static (Sockaddr, error) anyToSockaddr(nint fd, ж<RawSockaddrAny> Ꮡrsa) {
    ref var rsa = ref Ꮡrsa.DerefOrNull();

    switch (rsa.Addr.Family) {
    case var ᴛ when ᴛ == AF_LINK: {
        var pp = Ꮡrsa.Reinterpret<RawSockaddrAny, RawSockaddrDatalink>();
        var sa = @new<SockaddrDatalink>();
        sa.Len = pp.Len;
        sa.Family = pp.Family;
        sa.Index = pp.Index;
        sa.Type = pp.Type;
        sa.Nlen = pp.Nlen;
        sa.Alen = pp.Alen;
        sa.Slen = pp.Slen;
        sa.Data.Assign(pp.Data.ΔCopy());
        return (new SockaddrDatalinkжSockaddr(sa), default);
    }
    case var ᴛ when ᴛ == AF_UNIX: {
        var pp = Ꮡrsa.Reinterpret<RawSockaddrAny, RawSockaddrUnix>();
        if (pp.Len < 2 || pp.Len > SizeofSockaddrUnix) {
            return (default, EINVAL);
        }
        var sa = @new<SockaddrUnix>();

        nint n = (nint)pp.Len - 2;
        for (nint i = 0; i < n; i++) {
            if (pp.Path[i] == 0) {
                n = i;
                break;
            }
        }
        sa.Name = (@string)@unsafe.Slice(pp.ᏑPath.ΔInlineArray<int8>().at<int8>(0).Reinterpret<int8, byte>(), n);
        return (new SockaddrUnixжSockaddr(sa), default);
    }
    case var ᴛ when ᴛ == AF_INET: {
        var pp = Ꮡrsa.Reinterpret<RawSockaddrAny, RawSockaddrInet4>();
        var sa = @new<SockaddrInet4>();
        var p = @unsafe.ArrayPointer<byte>.Of(pp.ᏑPort, 2);
        sa.Port = ((nint)p.ElementRef(0) << 8) + (nint)p.ElementRef(1);
        sa.Addr.Assign(pp.Addr.ΔCopy());
        return (new SockaddrInet4жSockaddr(sa), default);
    }
    case var ᴛ when ᴛ == AF_INET6: {
        var pp = Ꮡrsa.Reinterpret<RawSockaddrAny, RawSockaddrInet6>();
        var sa = @new<SockaddrInet6>();
        var p = @unsafe.ArrayPointer<byte>.Of(pp.ᏑPort, 2);
        sa.Port = ((nint)p.ElementRef(0) << 8) + (nint)p.ElementRef(1);
        sa.ZoneId = pp.Scope_id;
        sa.Addr.Assign(pp.Addr.ΔCopy());
        return (new SockaddrInet6жSockaddr(sa), default);
    }}

    return anyToSockaddrGOOS(fd, Ꮡrsa);
}

public static (nint nfd, Sockaddr sa, error err) Accept(nint fd) {
    nint nfd = default;
    Sockaddr sa = default;
    error err = default;

    ref var rsa = ref heap(new RawSockaddrAny(), out var Ꮡrsa);
    ref var len = ref heap(new _Socklen(), out var Ꮡlen);
    len = SizeofSockaddrAny;
    (nfd, err) = accept(fd, Ꮡrsa, Ꮡlen);
    if (err != nil) {
        return (nfd, sa, err);
    }
    if ((runtime.GOOS == "darwin"u8 || runtime.GOOS == "ios"u8) && len == 0) {
        Close(nfd);
        return (0, default, ECONNABORTED);
    }
    (sa, err) = anyToSockaddr(fd, Ꮡrsa);
    if (err != nil) {
        Close(nfd);
        nfd = 0;
    }
    return (nfd, sa, err);
}

public static (Sockaddr sa, error err) Getsockname(nint fd) {
    Sockaddr sa = default;
    error err = default;

    ref var rsa = ref heap(new RawSockaddrAny(), out var Ꮡrsa);
    ref var len = ref heap(new _Socklen(), out var Ꮡlen);
    len = SizeofSockaddrAny;
    err = getsockname(fd, Ꮡrsa, Ꮡlen); if (err != nil) {
        return (sa, err);
    }
    if (runtime.GOOS == "dragonfly"u8 && rsa.Addr.Family == AF_UNSPEC && rsa.Addr.Len == 0) {
        rsa.Addr.Family = AF_UNIX;
        rsa.Addr.Len = SizeofSockaddrUnix;
    }
    return anyToSockaddr(fd, Ꮡrsa);
}

public static (@string, error) GetsockoptString(nint fd, nint level, nint opt) {
    var buf = new slice<byte>(256);
    ref var vallen = ref heap<_Socklen>((_Socklen)(uint32)len(buf), out var Ꮡvallen);
    var err = getsockopt(fd, level, opt, @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), Ꮡvallen);
    if (err != nil) {
        return ("", err);
    }
    return (ByteSliceToString(buf.slice(0, (nint)(vallen))), default);
}

internal static (nint n, nint oobn, nint recvflags, error err) recvmsgRaw(nint fd, slice<Iovec> iov, slice<byte> oob, nint flags, ж<RawSockaddrAny> rsa) {
    nint n = default;
    nint oobn = default;
    nint recvflags = default;
    error err = default;

    ref var msg = ref heap(new Msghdr(), out var Ꮡmsg);
    msg.Name = rsa.Reinterpret<RawSockaddrAny, byte>();
    msg.Namelen = (uint32)SizeofSockaddrAny;
    ref var dummy = ref heap(new byte(), out var Ꮡdummy);
    if (len(oob) > 0) {
        if (emptyIovecs(iov)) {
            array<Iovec> iova = new(1);
            iova[0].Base = Ꮡdummy;
            iova[0].SetLen(1);
            iov = iova[..];
        }
        msg.Control = Ꮡ(oob, 0);
        msg.SetControllen(len(oob));
    }
    if (len(iov) > 0) {
        msg.Iov = Ꮡ(iov, 0);
        msg.SetIovlen(len(iov));
    }
    (n, err) = recvmsg(fd, Ꮡmsg, flags); if (err != nil) {
        return (n, oobn, recvflags, err);
    }
    oobn = (nint)msg.Controllen;
    recvflags = (nint)msg.Flags;
    return (n, oobn, recvflags, err);
}

internal static (nint n, error err) sendmsgN(nint fd, slice<Iovec> iov, slice<byte> oob, @unsafe.Pointer ptr, _Socklen salen, nint flags) {
    nint n = default;
    error err = default;

    ref var msg = ref heap(new Msghdr(), out var Ꮡmsg);
    msg.Name = @unsafe.Pointer.To<byte>((@unsafe.Pointer)ptr);
    msg.Namelen = (uint32)salen;
    ref var dummy = ref heap(new byte(), out var Ꮡdummy);
    bool empty = default;
    if (len(oob) > 0) {
        empty = emptyIovecs(iov);
        if (empty) {
            array<Iovec> iova = new(1);
            iova[0].Base = Ꮡdummy;
            iova[0].SetLen(1);
            iov = iova[..];
        }
        msg.Control = Ꮡ(oob, 0);
        msg.SetControllen(len(oob));
    }
    if (len(iov) > 0) {
        msg.Iov = Ꮡ(iov, 0);
        msg.SetIovlen(len(iov));
    }
    (n, err) = sendmsg(fd, Ꮡmsg, flags); if (err != nil) {
        return (0, err);
    }
    if (len(oob) > 0 && empty) {
        n = 0;
    }
    return (n, default);
}

public static (nint n, error err) Kevent(nint kq, slice<Kevent_t> changes, slice<Kevent_t> events, ж<Timespec> timeout) {
    @unsafe.Pointer change = default, @event = default;
    if (len(changes) > 0) {
        change = @unsafe.Pointer.FromPinnedBox(Ꮡ(changes, 0));
    }
    if (len(events) > 0) {
        @event = @unsafe.Pointer.FromPinnedBox(Ꮡ(events, 0));
    }
    return kevent(kq, change, len(changes), @event, len(events), timeout);
}

internal static (slice<_C_int>, error) sysctlmib(@string name, params ꓸꓸꓸnint argsʗp) {
    var args = argsʗp.sslice();

    var (mib, err) = nametomib(name);
    if (err != nil) {
        return (default, err);
    }

    foreach (var (_, a) in range(args)) {
        mib = append(mib, (_C_int)(int32)a);
    }

    return (mib, default);
}

public static (@string, error) Sysctl(@string name) {
    return SysctlArgs(name);
}

public static (@string, error) SysctlArgs(@string name, params ꓸꓸꓸnint argsʗp) {
    var args = argsʗp;

    var (buf, err) = SysctlRaw(name, args.ꓸꓸꓸ);
    if (err != nil) {
        return ("", err);
    }
    nint n = len(buf);

    if (n > 0 && buf[n - 1] == '\x00') {
        n--;
    }
    return ((@string)(buf.slice(0, n)), default);
}

public static (uint32, error) SysctlUint32(@string name) {
    return SysctlUint32Args(name);
}

public static (uint32, error) SysctlUint32Args(@string name, params ꓸꓸꓸnint argsʗp) {
    var args = argsʗp;

    var (mib, err) = sysctlmib(name, args.ꓸꓸꓸ);
    if (err != nil) {
        return (0, err);
    }

    ref var n = ref heap<uintptr>((uintptr)4, out var Ꮡn);
    var buf = new slice<byte>(4);
    var errΔ1 = sysctl(mib, Ꮡ(buf, 0), Ꮡn, nil, 0); if (errΔ1 != nil) {
        return (0, errΔ1);
    }
    if (n != 4) {
        return (0, EIO);
    }
    return (~Ꮡ(buf, 0).Reinterpret<byte, uint32>(), default);
}

public static (uint64, error) SysctlUint64(@string name, params ꓸꓸꓸnint argsʗp) {
    var args = argsʗp;

    var (mib, err) = sysctlmib(name, args.ꓸꓸꓸ);
    if (err != nil) {
        return (0, err);
    }

    ref var n = ref heap<uintptr>((uintptr)8, out var Ꮡn);
    var buf = new slice<byte>(8);
    var errΔ1 = sysctl(mib, Ꮡ(buf, 0), Ꮡn, nil, 0); if (errΔ1 != nil) {
        return (0, errΔ1);
    }
    if (n != 8) {
        return (0, EIO);
    }
    return (~Ꮡ(buf, 0).Reinterpret<byte, uint64>(), default);
}

public static (slice<byte>, error) SysctlRaw(@string name, params ꓸꓸꓸnint argsʗp) {
    var args = argsʗp;

    var (mib, err) = sysctlmib(name, args.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }

    ref var n = ref heap<uintptr>((uintptr)0, out var Ꮡn);
    var errΔ1 = sysctl(mib, nil, Ꮡn, nil, 0); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    if (n == 0) {
        return (default, default);
    }

    var buf = new slice<byte>((nint)(n));
    var errΔ2 = sysctl(mib, Ꮡ(buf, 0), Ꮡn, nil, 0); if (errΔ2 != nil) {
        return (default, errΔ2);
    }

    return (buf.slice(0, n), default);
}

public static (ж<Clockinfo>, error) SysctlClockinfo(@string name) {
    var (mib, err) = sysctlmib(name);
    if (err != nil) {
        return (default, err);
    }

    ref var n = ref heap<uintptr>((uintptr)SizeofClockinfo, out var Ꮡn);
    ref var ci = ref heap(new Clockinfo(), out var Ꮡci);
    var errΔ1 = sysctl(mib, Ꮡci.Reinterpret<Clockinfo, byte>(), Ꮡn, nil, 0); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    if (n != SizeofClockinfo) {
        return (default, EIO);
    }
    return (Ꮡci, default);
}

public static (ж<Timeval>, error) SysctlTimeval(@string name) {
    var (mib, err) = sysctlmib(name);
    if (err != nil) {
        return (default, err);
    }

    ref var tv = ref heap(new Timeval(), out var Ꮡtv);
    ref var n = ref heap<uintptr>((uintptr)/* unsafe.Sizeof(tv) */ (uintptr)16, out var Ꮡn);
    var errΔ1 = sysctl(mib, Ꮡtv.Reinterpret<Timeval, byte>(), Ꮡn, nil, 0); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    if (n != /* unsafe.Sizeof(tv) */ (uintptr)16) {
        return (default, EIO);
    }
    return (Ꮡtv, default);
}

public static error Utimes(@string path, slice<Timeval> tv) {
    if (tv == nil) {
        return utimes(path, ж<array<Timeval>>.NilBoxOfDims(2L));
    }
    if (len(tv) != 2) {
        return EINVAL;
    }
    return utimes(path, array<Timeval>.AliasPointer(Ꮡ(tv, 0), 2));
}

public static error UtimesNano(@string path, slice<Timespec> ts) {
    if (ts == nil) {
        var errΔ1 = utimensat(AT_FDCWD, path, ж<array<Timespec>>.NilBoxOfDims(2L), 0);
        if (!AreEqual(errΔ1, ENOSYS)) {
            return errΔ1;
        }
        return utimes(path, ж<array<Timeval>>.NilBoxOfDims(2L));
    }
    if (len(ts) != 2) {
        return EINVAL;
    }
    var err = utimensat(AT_FDCWD, path, array<Timespec>.AliasPointer(Ꮡ(ts, 0), 2), 0);
    if (!AreEqual(err, ENOSYS)) {
        return err;
    }
    ref var tv = ref heap<array<Timeval>>(array<Timeval>([
        NsecToTimeval(TimespecToNsec(ts[0])),
        NsecToTimeval(TimespecToNsec(ts[1]))
    ]), out var Ꮡtv);
    return utimes(path, array<Timeval>.AliasPointer(Ꮡtv.at<Timeval>(0), 2));
}

public static error UtimesNanoAt(nint dirfd, @string path, slice<Timespec> ts, nint flags) {
    if (ts == nil) {
        return utimensat(dirfd, path, ж<array<Timespec>>.NilBoxOfDims(2L), flags);
    }
    if (len(ts) != 2) {
        return EINVAL;
    }
    return utimensat(dirfd, path, array<Timespec>.AliasPointer(Ꮡ(ts, 0), 2), flags);
}

public static error Futimes(nint fd, slice<Timeval> tv) {
    if (tv == nil) {
        return futimes(fd, ж<array<Timeval>>.NilBoxOfDims(2L));
    }
    if (len(tv) != 2) {
        return EINVAL;
    }
    return futimes(fd, array<Timeval>.AliasPointer(Ꮡ(tv, 0), 2));
}

public static (nint n, error err) Poll(slice<PollFd> fds, nint timeout) {
    if (len(fds) == 0) {
        return poll(nil, 0, timeout);
    }
    return poll(Ꮡ(fds, 0), len(fds), timeout);
}

} // end unix_package
