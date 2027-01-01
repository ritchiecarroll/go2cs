// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using syscall = syscall_package;

partial class unix_package {

internal static Timespec setTimespec(int64 sec, int64 nsec) {
    return new Timespec(Sec: sec, Nsec: nsec);
}

internal static Timeval setTimeval(int64 sec, int64 usec) {
    return new Timeval(Sec: sec, Usec: (int32)usec);
}

public static void SetKevent(ж<Kevent_t> Ꮡk, nint fd, nint mode, nint flags) {
    ref var k = ref Ꮡk.DerefOrNull();

    k.Ident = (uint64)fd;
    k.Filter = (int16)mode;
    k.Flags = (uint16)flags;
}

internal static void SetLen⁔(/*this*/ ref Iovec iov, nint length) {
    iov.Len = (uint64)length;
}

internal static void SetControllen⁔(/*this*/ ref Msghdr msghdr, nint length) {
    msghdr.Controllen = (uint32)length;
}

internal static void SetIovlen⁔(/*this*/ ref Msghdr msghdr, nint length) {
    msghdr.Iovlen = (int32)length;
}

internal static void SetLen⁔(/*this*/ ref Cmsghdr cmsg, nint length) {
    cmsg.Len = (uint32)length;
}

/*linkname*/ public static partial (uintptr r1, uintptr r2, syscall.Errno err) Syscall9(uintptr num, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6, uintptr a7, uintptr a8, uintptr a9) {
    var (ᴛ1, ᴛ2, ᴛ3) = syscall.Syscall9((uintptr)num, (uintptr)a1, (uintptr)a2, (uintptr)a3, (uintptr)a4, (uintptr)a5, (uintptr)a6, (uintptr)a7, (uintptr)a8, (uintptr)a9);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (syscall.Errno)(uintptr)ᴛ3);
}

} // end unix_package
