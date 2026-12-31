// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//go:build unix || windows
namespace go;

using runtime = runtime_package;
using syscall = syscall_package;
using @internal;

partial class net_package {

internal static error setNoDelay(ж<netFD> fd, bool noDelay) {
    var evalᴛ1 = boolint(noDelay);
    var err = fd.Ꮡpfd.SetsockoptInt(syscall.IPPROTO_TCP, syscall.TCP_NODELAY, evalᴛ1);
    runtime.KeepAlive(fd.OrTypedNil());
    return wrapSyscallError(setsockoptˢ, err);
}

} // end net_package
