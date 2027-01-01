// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

// import _ "unsafe" (nothing to initialize)

partial class cpu_package {

/*linkname*/ internal static partial slice<uintptr> runtime_getAuxv() {
    return go.runtime_package.GoLinknameGetAuxv();
}

internal static void initΔ1() {
    getAuxvFn = runtime_getAuxv;
}

} // end cpu_package
