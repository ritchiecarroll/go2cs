// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using errors = errors_package;
using exec = os.exec_package;
using os;

partial class execabs_package {

internal static bool isGo119ErrDot(error err) {
    return errors.Is(err, exec.ErrDot);
}

internal static bool isGo119ErrFieldSet(ref exec.Cmd cmd) {
    return cmd.Err != nil;
}

} // end execabs_package
