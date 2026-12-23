// cgroup_linux_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// A CPU made outside this package, whose fields are its own. A linux program's start opens the files of its CPU cgroup by
// a short way (runtime/linux/cgroup_linux_impl.cs says why) and hands them to ReadCPULimit, as OpenCPU would.

// Hand-owned (no cgroup_linux_impl.go exists, so a reconvert never regenerates it).
[module: go.GoManualConversion]

namespace go.@internal.runtime;

partial class cgroup_package
{
    /// <summary>The CPU over files opened by the caller: cpu.max, or cpu.cfs_quota_us and cpu.cfs_period_us.</summary>
    public static CPU GoOpenedCPU(int version, nint quotaFD, nint periodFD) =>
        new() { version = (Version)version, quotaFD = quotaFD, periodFD = periodFD };
}
