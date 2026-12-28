// linkname_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// go2cs HAND-OWNED: the body that a module's //go:linkname pull of net/url.(*URL).setPath forwards to (the converter's
// linknamePullBodies, linknamePulls.go). Go keeps the method linkable for github.com/sagernet/sing.
[module: go.GoManualConversion]

namespace go.net;

partial class url_package {

public static error GoLinknameSetPath(ж<URL> u, @string p) { return u.setPath(p); }

} // end url_package
