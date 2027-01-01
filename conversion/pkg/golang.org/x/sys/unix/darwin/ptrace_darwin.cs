// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class unix_package {

internal static error ptrace(nint request, nint pid, uintptr addr, uintptr data) {
    return ptrace1(request, pid, addr, data);
}

} // end unix_package
