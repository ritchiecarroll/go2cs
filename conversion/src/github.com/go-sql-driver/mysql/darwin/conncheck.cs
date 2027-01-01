// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2019 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using errors = errors_package;
using io = io_package;
using net = net_package;
using syscall = syscall_package;

partial class mysql_package {

internal static error errUnexpectedRead = errors.New("unexpected read from socket");

internal static error connCheck(net.Conn conn) {
    ref var sysErr = ref heap<error>(out var ᏑsysErr);

    var (sysConn, ok) = conn._<syscall.Conn>(ᐧ);
    if (!ok) {
        return default;
    }
    var (rawConn, err) = sysConn.SyscallConn();
    if (err != nil) {
        return err;
    }

    err = rawConn.Read([GoFunc("connCheck.func1")] (uintptr fd) => {
        array<byte> buf = new(1);
        var (n, errΔ1) = syscall.Read((nint)fd, buf[..]);
        switch (ᐧ) {
        case {} when n == 0 && errΔ1 == nil: {
            ᏑsysErr.ValueSlot = io.EOF;
            break;
        }
        case {} when n is > 0: {
            ᏑsysErr.ValueSlot = errUnexpectedRead;
            break;
        }
        case {} when AreEqual(errΔ1, syscall.EAGAIN) || AreEqual(errΔ1, syscall.EWOULDBLOCK): {
            ᏑsysErr.ValueSlot = default;
            break;
        }
        default: {
            ᏑsysErr.ValueSlot = errΔ1;
            break;
        }}

        return true;
    });
    if (err != nil) {
        return err;
    }

    return sysErr;
}

} // end mysql_package
