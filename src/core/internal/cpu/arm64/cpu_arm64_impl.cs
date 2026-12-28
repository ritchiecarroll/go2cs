// cpu_arm64_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// Two of the ID-register reads that Go implements in assembly (cpu_arm64.s), answered by golib's GoCpu as in
// golang.org/x/sys/cpu. getMIDR has its body in linux-arm64/, the one flavour that calls it.
using go.golib;

[module: go.GoManualConversion]

namespace go.@internal;

partial class cpu_package {

internal static partial uint64 getisar0() => GoCpu.Getisar0();

internal static partial uint64 getpfr0() => GoCpu.Getpfr0();

} // end cpu_package
