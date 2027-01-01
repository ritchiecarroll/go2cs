// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

// import _ "unsafe" (nothing to initialize)

partial class unix_package {

/*linkname*/ internal static partial (uintptr r1, uintptr r2, Errno err) syscall_syscall(uintptr fn, uintptr a1, uintptr a2, uintptr a3) {
    var (ᴛ1, ᴛ2, ᴛ3) = go.syscall_package.Syscall((uintptr)fn, (uintptr)a1, (uintptr)a2, (uintptr)a3);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (Errno)(uintptr)ᴛ3);
}
/*linkname*/ internal static partial (uintptr r1, uintptr r2, Errno err) syscall_syscall6(uintptr fn, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6) {
    var (ᴛ1, ᴛ2, ᴛ3) = go.syscall_package.Syscall6((uintptr)fn, (uintptr)a1, (uintptr)a2, (uintptr)a3, (uintptr)a4, (uintptr)a5, (uintptr)a6);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (Errno)(uintptr)ᴛ3);
}
/*linkname*/ internal static partial (uintptr r1, uintptr r2, Errno err) syscall_syscall6X(uintptr fn, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6) {
    var (ᴛ1, ᴛ2, ᴛ3) = go.syscall_package.GoSyscall6X((uintptr)fn, (uintptr)a1, (uintptr)a2, (uintptr)a3, (uintptr)a4, (uintptr)a5, (uintptr)a6);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (Errno)(uintptr)ᴛ3);
}
/*linkname*/ internal static partial (uintptr r1, uintptr r2, Errno err) syscall_syscall9(uintptr fn, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6, uintptr a7, uintptr a8, uintptr a9) {
    var (ᴛ1, ᴛ2, ᴛ3) = go.syscall_package.Syscall9((uintptr)fn, (uintptr)a1, (uintptr)a2, (uintptr)a3, (uintptr)a4, (uintptr)a5, (uintptr)a6, (uintptr)a7, (uintptr)a8, (uintptr)a9);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (Errno)(uintptr)ᴛ3);
}
/*linkname*/ internal static partial (uintptr r1, uintptr r2, Errno err) syscall_rawSyscall(uintptr fn, uintptr a1, uintptr a2, uintptr a3) {
    var (ᴛ1, ᴛ2, ᴛ3) = go.syscall_package.RawSyscall((uintptr)fn, (uintptr)a1, (uintptr)a2, (uintptr)a3);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (Errno)(uintptr)ᴛ3);
}
/*linkname*/ internal static partial (uintptr r1, uintptr r2, Errno err) syscall_rawSyscall6(uintptr fn, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6) {
    var (ᴛ1, ᴛ2, ᴛ3) = go.syscall_package.RawSyscall6((uintptr)fn, (uintptr)a1, (uintptr)a2, (uintptr)a3, (uintptr)a4, (uintptr)a5, (uintptr)a6);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (Errno)(uintptr)ᴛ3);
}
/*linkname*/ internal static partial (uintptr r1, uintptr r2, Errno err) syscall_syscallPtr(uintptr fn, uintptr a1, uintptr a2, uintptr a3) {
    var (ᴛ1, ᴛ2, ᴛ3) = go.syscall_package.GoSyscallPtr((uintptr)fn, (uintptr)a1, (uintptr)a2, (uintptr)a3);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (Errno)(uintptr)ᴛ3);
}

} // end unix_package
