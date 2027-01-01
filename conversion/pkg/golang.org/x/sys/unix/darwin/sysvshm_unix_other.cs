// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class unix_package {

public static (nint result, error err) SysvShmCtl(nint id, nint cmd, ж<SysvShmDesc> desc) {
    return shmctl(id, cmd, desc);
}

} // end unix_package
