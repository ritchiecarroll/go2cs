// cpu_gc_arm64_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// The four ID-register reads that Go implements in assembly (cpu_arm64.s). doinit makes them on linux when it cannot
// read /proc/self/auxv. golib's GoCpu builds each register from the kernel's own feature bits; a module's copy of this
// package has the same answers through the converter's asmForwardBodies.
using go.golib;

[module: go.GoManualConversion]

namespace go.vendor.golang.org.x.sys;

partial class cpu_package {

internal static partial uint64 getisar0() => GoCpu.Getisar0();
internal static partial uint64 getisar1() => GoCpu.Getisar1();
internal static partial uint64 getpfr0() => GoCpu.Getpfr0();
internal static partial uint64 getzfr0() => GoCpu.Getzfr0();

} // end cpu_package
