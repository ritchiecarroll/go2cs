// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2013 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using io = io_package;

partial class mysql_package {

internal static UntypedInt defaultBufSize => 4096;
internal static UntypedInt maxCachedBufSize => /* 256 * 1024 */ 262144;

internal delegate (nint, error) readerFunc(slice<byte> _);

partial struct buffer {
    internal slice<byte> buf;
    internal slice<byte> cachedBuf;
}

internal static buffer newBuffer() {
    return new buffer(
        cachedBuf: new slice<byte>(defaultBufSize)
    );
}

internal static bool busy⁔(/*this*/ ref buffer b) {
    return len(b.buf) > 0;
}

internal static nint len⁔(/*this*/ ref buffer b) {
    return len(b.buf);
}

internal static error fill⁔(/*this*/ ref buffer b, nint need, readerFunc r) {
    var dest = b.cachedBuf;

    if (need > len(dest)) {
        dest = new slice<byte>(((need / (nint)defaultBufSize) + 1) * (nint)defaultBufSize);

        if (len(dest) <= maxCachedBufSize) {
            b.cachedBuf = dest;
        }
    }

    nint n = len(b.buf);
    copy(dest.slice(0, n), b.buf);

    for (;;) {
        var (nn, err) = r(dest.slice(n));
        n += nn;

        if (err == nil && n < need) {
            continue;
        }

        b.buf = dest.slice(0, n);

        if (AreEqual(err, io.EOF)) {
            if (n < need) {
                err = io.ErrUnexpectedEOF;
            } else {
                err = default;
            }
        }
        return err;
    }
}

internal static slice<byte> readNext⁔(/*this*/ ref buffer b, nint need) {
    var data = b.buf.slice(0, need, need);
    b.buf = b.buf.slice(need);
    return data;
}

internal static (slice<byte>, error) takeBuffer⁔(/*this*/ ref buffer b, nint length) {
    if (b.busy()) {
        return (default, ErrBusyBuffer);
    }

    if (length <= len(b.cachedBuf)) {
        return (b.cachedBuf.slice(0, length), default);
    }

    if (length < maxCachedBufSize) {
        b.cachedBuf = new slice<byte>(length);
        return (b.cachedBuf, default);
    }

    return (new slice<byte>(length), default);
}

internal static (slice<byte>, error) takeSmallBuffer⁔(/*this*/ ref buffer b, nint length) {
    if (b.busy()) {
        return (default, ErrBusyBuffer);
    }
    return (b.cachedBuf.slice(0, length), default);
}

internal static (slice<byte>, error) takeCompleteBuffer⁔(/*this*/ ref buffer b) {
    if (b.busy()) {
        return (default, ErrBusyBuffer);
    }
    return (b.cachedBuf, default);
}

internal static void store⁔(/*this*/ ref buffer b, slice<byte> buf) {
    if (cap(buf) <= maxCachedBufSize && cap(buf) > cap(b.cachedBuf)) {
        b.cachedBuf = buf.slice(0, cap(buf));
    }
}

} // end mysql_package
