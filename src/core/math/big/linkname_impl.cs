// linkname_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// This file is derived from or inspired by Go, whose notice it carries (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - GoLinknameShlVU, GoLinknameAddMulVVW: DERIVED FROM src/math/big/arith_decl.go, Go 1.26.12, funcs shlVU, addMulVVW. Go's bodies.
// - The rest: original go2cs code, one call each.

// go2cs HAND-OWNED: the bodies that a module's //go:linkname pull of a math/big word loop forwards to (the converter's
// linknamePullBodies, linknamePulls.go). Go keeps these seven linkable for github.com/remyoudompheng/bigfft, which
// modernc.org's packages multiply large numbers with. The standard library is converted with the tag math_big_pure_go, and
// arith_decl_pure.go gives none of them a handle and does not declare the last two at all: arith_decl.go does, with the
// bodies that are written here.
[module: go.GoManualConversion]

namespace go.math;

partial class big_package {

public static Word GoLinknameAddVV(slice<Word> z, slice<Word> x, slice<Word> y) { return addVV(z, x, y); }

public static Word GoLinknameSubVV(slice<Word> z, slice<Word> x, slice<Word> y) { return subVV(z, x, y); }

public static Word GoLinknameAddVW(slice<Word> z, slice<Word> x, Word y) { return addVW(z, x, y); }

public static Word GoLinknameSubVW(slice<Word> z, slice<Word> x, Word y) { return subVW(z, x, y); }

public static Word GoLinknameMulAddVWW(slice<Word> z, slice<Word> x, Word m, Word a) { return mulAddVWW(z, x, m, a); }

// shlVU is Go's name before 1.26 for lshVU, which takes no shift of 0.
public static Word GoLinknameShlVU(slice<Word> z, slice<Word> x, nuint s) {
    if (s == 0) {
        copy(z, x);
        return 0;
    }
    return lshVU(z, x, s);
}

// addMulVVW is Go's name before 1.26 for addMulVVWW without the word to add: z += x*y.
public static Word GoLinknameAddMulVVW(slice<Word> z, slice<Word> x, Word y) { return addMulVVWW(z, z, x, y, 0); }

} // end big_package
