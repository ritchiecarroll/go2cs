// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using @unsafe = unsafe_package;

partial class unix_package {

public static (nint, error) FcntlInt(uintptr fd, nint cmd, nint arg) {
    return fcntl((nint)fd, cmd, arg);
}

public static error FcntlFlock(uintptr fd, nint cmd, ж<Flock_t> lk) {
    var (_, err) = fcntlPtr((nint)fd, cmd, @unsafe.Pointer.FromPinnedBox(lk));
    return err;
}

public static error FcntlFstore(uintptr fd, nint cmd, ж<Fstore_t> fstore) {
    var (_, err) = fcntlPtr((nint)fd, cmd, @unsafe.Pointer.FromPinnedBox(fstore));
    return err;
}

} // end unix_package
