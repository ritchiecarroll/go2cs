// linkname_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// go2cs HAND-OWNED: the body that a module's //go:linkname pull of crypto/tls.aeadAESGCMTLS13 forwards to (the converter's
// linknamePullBodies, linknamePulls.go). Go keeps the function linkable for github.com/quic-go/quic-go, nebula, v2ray and
// xray, which seal their packets with it. Its result is of crypto/tls's unexported interface aead; each of them declares
// it as the cipher.AEAD that aead holds.
[module: go.GoManualConversion]

namespace go.crypto;

using cipher = go.crypto.cipher_package;

partial class tls_package {

public static cipher.AEAD GoLinknameAeadAESGCMTLS13(slice<byte> key, slice<byte> nonceMask) { return aeadAESGCMTLS13(key, nonceMask); }

} // end tls_package
